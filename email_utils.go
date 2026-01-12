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
		"footer": {
			Subject: "",
			Body:    "<br><br><hr><small>Để hủy nhận email này, <a href='%s'>nhấn vào đây</a>.</small>",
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
		"footer": {
			Subject: "",
			Body:    "<br><br><hr><small>今後このメールを受け取らない場合は、<a href='%s'>こちらをクリック</a>してください。</small>",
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
		"footer": {
			Subject: "",
			Body:    "<br><br><hr><small>Para dejar de recibir estos correos, <a href='%s'>haz clic aquí</a>.</small>",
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
		"footer": {
			Subject: "",
			Body:    "<br><br><hr><small>To stop receiving these emails, <a href='%s'>click here</a>.</small>",
		},
	},
}

func getEmailContent(lang, typeKey, link, hours, unsubLink string, hoursInt int64) (string, string) {
	// Fallback to English if lang not found
	if _, ok := emailTemplates[lang]; !ok {
		lang = "en"
	}

	tmpl := emailTemplates[lang][typeKey]
	footerTmpl := emailTemplates[lang]["footer"]

	footer := fmt.Sprintf(footerTmpl.Body, unsubLink)

	// Format body based on type
	if typeKey == "alert" {
		return tmpl.Subject, fmt.Sprintf(tmpl.Body, hours, hoursInt) + footer
	}
	return tmpl.Subject, fmt.Sprintf(tmpl.Body, link) + footer
}
