package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"google.golang.org/api/iterator"
	"gopkg.in/gomail.v2"
)

// --- CONFIGURATION ---
var (
	// We load environment variables in main() now, so these will be initialized there
	ProjectID   string
	AppURL      string
	AppSecret   string
	EmailUser   string
	EmailPass   string
	FrontendURL string
)

// --- DATA STRUCTURE ---
type RequestBody struct {
	Owner      string `json:"owner"`
	Subscriber string `json:"subscriber"`
	Hours      int    `json:"hours"`
	Secret     string `json:"secret"`
	Language   string `json:"language"` // en, vn, ja, es
}

func main() {
	// 0. Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	// Initialize Config
	ProjectID = os.Getenv("GOOGLE_CLOUD_PROJECT")
	AppURL = os.Getenv("APP_URL")
	AppSecret = os.Getenv("APP_SECRET")
	EmailUser = os.Getenv("EMAIL_USER")
	EmailPass = os.Getenv("EMAIL_PASS")
	FrontendURL = os.Getenv("FRONTEND_URL")

	// 1. Initialize Firestore
	ctx := context.Background()

	client, err := firestore.NewClientWithDatabase(ctx, ProjectID, "im-ok")
	if err != nil {
		log.Fatalf("Error init firestore: %v\n", err)
	}
	defer client.Close()

	// 2. Setup Server
	r := gin.Default()

	// 3. CORS (Security)
	// Allow all origins for now to fix connection issues
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"POST", "GET", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// --- ROUTES ---

	// A. Health Check
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "I'm OK Backend is Running")
	})

	// B. Setup Monitor (Protected by Secret Code)
	r.POST("/api/setup", func(c *gin.Context) {
		var req RequestBody
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Data"})
			return
		}

		// THE GATEKEEPER CHECK
		if req.Secret != AppSecret {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Incorrect Secret Code"})
			return
		}

		// Create Monitor
		token := uuid.New().String()
		// Use email as ID (replace dots with underscores for safety)
		docID := strings.ReplaceAll(req.Owner, ".", "_")

		_, err = client.Collection("monitors").Doc(docID).Set(ctx, map[string]interface{}{
			"ownerEmail":      req.Owner,
			"subscriberEmail": req.Subscriber,
			"timeoutHours":    req.Hours,
			"lastCheckIn":     firestore.ServerTimestamp,
			"status":          "PENDING",
			"magicToken":      token,
			"language":        req.Language,
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Error"})
			return
		}

		// Send Activation Email
		link := fmt.Sprintf("%s/api/verify?id=%s&token=%s", AppURL, docID, token)

		subject, body := getEmailContent(req.Language, "activation", link, "", link, 0)
		go sendEmail(req.Owner, subject, body)

		c.JSON(http.StatusOK, gin.H{"message": "Monitor Created! Check your email."})
	})

	// C. Verify / Check-In (The Magic Link)
	r.GET("/api/verify", func(c *gin.Context) {
		id := c.Query("id")
		token := c.Query("token")

		docRef := client.Collection("monitors").Doc(id)
		doc, err := docRef.Get(ctx)
		if err != nil || !doc.Exists() {
			c.String(http.StatusForbidden, "Invalid Link (Monitor not found)")
			return
		}

		magicToken, _ := doc.DataAt("magicToken")
		if magicToken != token {
			c.String(http.StatusForbidden, "Invalid Token")
			return
		}

		// Reset Timer
		docRef.Update(ctx, []firestore.Update{
			{Path: "status", Value: "ACTIVE"},
			{Path: "lastCheckIn", Value: firestore.ServerTimestamp},
		})

		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, `
			<div style="text-align:center; padding:50px; font-family:sans-serif;">
				<h1 style="color:green; font-size:3rem;">I'm OK</h1>
				<h2>Check-in Successful</h2>
				<p>Timer has been reset.</p>
			</div>
		`)
	})

	// D. The Watchdog (Called by Cloud Scheduler)
	r.POST("/api/heartbeat", func(c *gin.Context) {
		iter := client.Collection("monitors").Where("status", "in", []string{"ACTIVE", "WARNING_SENT"}).Documents(ctx)
		now := time.Now()
		logs := []string{}

		for {
			doc, err := iter.Next()
			if err == iterator.Done {
				break
			}
			data := doc.Data()

			// Parse Times
			lastCheckIn := data["lastCheckIn"].(time.Time)
			timeoutHours := data["timeoutHours"].(int64)
			hoursPassed := now.Sub(lastCheckIn).Hours()

			owner := data["ownerEmail"].(string)
			sub := data["subscriberEmail"].(string)
			token := data["magicToken"].(string)
			status := data["status"].(string)

			// Fetch user's language (default to en)
			lang := "en"
			if val, ok := data["language"].(string); ok {
				lang = val
			}

			// Unsubscribe Link
			unsubLink := fmt.Sprintf("%s/api/unsubscribe?id=%s&token=%s", AppURL, doc.Ref.ID, token)

			// 1. WARNING (4 hours remaining)
			if hoursPassed >= float64(timeoutHours-4) && hoursPassed < float64(timeoutHours) && status == "ACTIVE" {
				link := fmt.Sprintf("%s/api/verify?id=%s&token=%s", AppURL, doc.Ref.ID, token)

				subject, body := getEmailContent(lang, "warning", link, "", unsubLink, 0)
				go sendEmail(owner, subject, body)

				doc.Ref.Update(ctx, []firestore.Update{{Path: "status", Value: "WARNING_SENT"}})
				logs = append(logs, "Warned "+owner)
			} else if hoursPassed >= float64(timeoutHours) && status != "TRIGGERED" {
				// 2. TRIGGER (Time is up)
				subject, body := getEmailContent(lang, "alert", "", fmt.Sprintf("%d", timeoutHours), unsubLink, timeoutHours)
				go sendEmail(sub, subject, body)

				doc.Ref.Update(ctx, []firestore.Update{{Path: "status", Value: "TRIGGERED"}})
				logs = append(logs, "Triggered alert for "+owner)
			}
		}
		c.String(http.StatusOK, strings.Join(logs, "\n"))
	})

	// Run Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}

func sendEmail(to, subject, body string) {
	if EmailUser == "" || EmailPass == "" {
		log.Println("Skipping email (No credentials):", subject)
		return
	}
	m := gomail.NewMessage()
	m.SetHeader("From", EmailUser)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer("smtp.gmail.com", 587, EmailUser, EmailPass)
	if err := d.DialAndSend(m); err != nil {
		log.Println("Error sending email:", err)
	}
}
