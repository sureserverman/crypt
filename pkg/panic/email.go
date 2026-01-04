package panic

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"time"

	"github.com/grahamgilbert/crypt/pkg/pref"
	"github.com/grahamgilbert/crypt/pkg/utils"
	"github.com/pkg/errors"
)

// SendPanicEmail sends an email alert when the panic password is detected
// Parameters:
//   - p: PrefInterface for accessing configuration preferences
//   - username: The username that triggered the panic password
//
// Returns:
//   - error: Any error encountered during email sending
func SendPanicEmail(p pref.PrefInterface, username string) error {
	log.Println("Panic password detected! Sending email alert...")

	// Get email configuration from preferences
	smtpServer, err := p.GetString("SMTPServer")
	if err != nil {
		return errors.Wrap(err, "failed to get SMTP server")
	}
	if smtpServer == "" {
		return errors.New("SMTP server not configured")
	}

	smtpPort, err := p.GetInt("SMTPPort")
	if err != nil {
		return errors.Wrap(err, "failed to get SMTP port")
	}

	smtpUsername, err := p.GetString("SMTPUsername")
	if err != nil {
		return errors.Wrap(err, "failed to get SMTP username")
	}

	smtpPassword, err := p.GetString("SMTPPassword")
	if err != nil {
		return errors.Wrap(err, "failed to get SMTP password")
	}

	emailFrom, err := p.GetString("PanicEmailFrom")
	if err != nil {
		return errors.Wrap(err, "failed to get email from address")
	}

	emailTo, err := p.GetString("PanicEmailRecipient")
	if err != nil {
		return errors.Wrap(err, "failed to get email recipient")
	}
	if emailTo == "" {
		return errors.New("panic email recipient not configured")
	}

	emailSubject, err := p.GetString("PanicEmailSubject")
	if err != nil {
		return errors.Wrap(err, "failed to get email subject")
	}

	// Get system information
	serialNumber := utils.GetSerial()
	computerName, err := utils.GetComputerName(&utils.ExecCmdRunner{})
	if err != nil {
		log.Printf("Warning: Could not get computer name: %v", err)
		computerName = "Unknown"
	}

	// Build email message
	timestamp := time.Now().Format("2006-01-02 15:04:05 MST")
	body := fmt.Sprintf(`PANIC PASSWORD ALERT

A panic password was used to attempt login on this system.

Details:
- Time: %s
- Username: %s
- Computer Name: %s
- Serial Number: %s

This is an automated alert from the Crypt panic password system.
`, timestamp, username, computerName, serialNumber)

	// Construct email headers and body
	message := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n",
		emailFrom, emailTo, emailSubject, body)

	// Connect to SMTP server
	serverAddr := fmt.Sprintf("%s:%d", smtpServer, smtpPort)

	// Set up authentication
	var auth smtp.Auth
	if smtpUsername != "" && smtpPassword != "" {
		auth = smtp.PlainAuth("", smtpUsername, smtpPassword, smtpServer)
	}

	// Set up TLS configuration
	tlsConfig := &tls.Config{
		ServerName: smtpServer,
	}

	// Try to send email with STARTTLS
	err = sendEmailWithSTARTTLS(serverAddr, auth, emailFrom, emailTo, message, tlsConfig)
	if err != nil {
		log.Printf("Failed to send email with STARTTLS: %v", err)
		// Fallback to plain SMTP if STARTTLS fails
		err = smtp.SendMail(serverAddr, auth, emailFrom, []string{emailTo}, []byte(message))
		if err != nil {
			return errors.Wrap(err, "failed to send panic email")
		}
	}

	log.Println("Panic email sent successfully")
	return nil
}

// sendEmailWithSTARTTLS sends an email using STARTTLS for encryption
func sendEmailWithSTARTTLS(addr string, auth smtp.Auth, from, to, msg string, tlsConfig *tls.Config) error {
	// Connect to the SMTP server
	client, err := smtp.Dial(addr)
	if err != nil {
		return errors.Wrap(err, "failed to connect to SMTP server")
	}
	defer client.Close()

	// Send STARTTLS command
	if err = client.StartTLS(tlsConfig); err != nil {
		return errors.Wrap(err, "failed to start TLS")
	}

	// Authenticate if auth is provided
	if auth != nil {
		if err = client.Auth(auth); err != nil {
			return errors.Wrap(err, "authentication failed")
		}
	}

	// Set sender
	if err = client.Mail(from); err != nil {
		return errors.Wrap(err, "failed to set sender")
	}

	// Set recipient
	if err = client.Rcpt(to); err != nil {
		return errors.Wrap(err, "failed to set recipient")
	}

	// Send the email body
	w, err := client.Data()
	if err != nil {
		return errors.Wrap(err, "failed to get data writer")
	}

	_, err = w.Write([]byte(msg))
	if err != nil {
		return errors.Wrap(err, "failed to write message")
	}

	err = w.Close()
	if err != nil {
		return errors.Wrap(err, "failed to close data writer")
	}

	return client.Quit()
}
