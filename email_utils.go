package main

import "fmt"

// use a map for better scalability
var emailTemplates = map[string]map[string]struct {
	Subject string
	Body    string
}{
	"vn": {
		"activation": {
			Subject: "Kích hoạt I'm OK",
			Body:    "Nhấn vào link để kích hoạt: <a href='%s'>KÍCH HOẠT NGAY</a>",
		},
		"warning": {
			Subject: "⚠️ Nhắc nhở check-in",
			Body:    "Sắp hết thời gian. <a href='%s'>Check-in ngay</a>",
		},
		"alert": {
			Subject: "🚨 KHẨN CẤP: Thông báo I'm OK",
			Body:    "Người dùng %s đã KHÔNG check-in trong %d giờ.",
		},
	},
	"ja": {
		"activation": {
			Subject: "I'm OK の有効化",
			Body:    "リンクをクリックして有効化してください: <a href='%s'>今すぐ有効化</a>",
		},
		"warning": {
			Subject: "⚠️ 確認のリマインダー",
			Body:    "時間が迫っています。<a href='%s'>今すぐチェックイン</a>",
		},
		"alert": {
			Subject: "🚨 緊急: I'm OK アラート",
			Body:    "ユーザー %s は %d 時間チェックインしていません。",
		},
	},
	"es": {
		"activation": {
			Subject: "Activar I'm OK",
			Body:    "Haz clic en el enlace para activar: <a href='%s'>ACTIVAR AHORA</a>",
		},
		"warning": {
			Subject: "⚠️ Recordatorio de registro",
			Body:    "El tiempo se acaba. <a href='%s'>Registrarse ahora</a>",
		},
		"alert": {
			Subject: "🚨 URGENTE: Alerta I'm OK",
			Body:    "El usuario %s NO se ha registrado por %d horas.",
		},
	},
	"en": {
		"activation": {
			Subject: "Activate I'm OK",
			Body:    "Click this link to activate your monitor: <a href='%s'>ACTIVATE NOW</a>",
		},
		"warning": {
			Subject: "⚠️ Check-in Reminder",
			Body:    "Time is running out. <a href='%s'>Click to Check In</a>",
		},
		"alert": {
			Subject: "🚨 URGENT: I'm OK Alert",
			Body:    "User %s has NOT checked in for %d hours.",
		},
	},
}

func getEmailContent(lang, typeKey, link, hours string, hoursInt int64) (string, string) {
	// Fallback to English if lang not found
	if _, ok := emailTemplates[lang]; !ok {
		lang = "en"
	}

	tmpl := emailTemplates[lang][typeKey]

	// Format body based on type
	if typeKey == "alert" {
		return tmpl.Subject, fmt.Sprintf(tmpl.Body, hours, hoursInt)
	}
	return tmpl.Subject, fmt.Sprintf(tmpl.Body, link)
}
