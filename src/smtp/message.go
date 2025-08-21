package smtp

import (
	"fmt"
	"strings"
	"time"

	"github.com/Lucas-Brites1/GopherSMTP/src/models"
)

func (c *SMTPClient) from() error {
	if err := c.writeFromConn("MAIL FROM:<%s>", c.Helper.Email.GetFirstHeader(models.FROM)); err != nil {
		return err
	}

	_, _, err := c.readFromConn(OK)
	return err
}

func (c *SMTPClient) to() error {
	allRecipients := make([]string, 0)
	c.Helper.Email.AppendTo(models.TO, &allRecipients)
	c.Helper.Email.AppendTo(models.CC, &allRecipients)
	c.Helper.Email.AppendTo(models.BCC, &allRecipients)

	for _, recipient := range allRecipients {
		if err := c.writeFromConn("RCPT TO:<%s>", recipient); err != nil {
			return err
		}

		if _, _, err := c.readFromConn(OK); err != nil {
			return err
		}
	}

	return nil
}

func (c *SMTPClient) data() error {
	if err := c.writeFromConn("DATA"); err != nil {
		return err
	}

	if _, _, err := c.readFromConn(StartMailInput); err != nil {
		return err
	}

	c.Buffer.Write(fmt.Sprintf("Subject: %s\r\n", c.Helper.Email.GetFirstHeader(models.SUBJECT)))
	c.Buffer.Write(fmt.Sprintf("From: %s\r\n", c.Helper.Email.GetFirstHeader(models.FROM)))

	if to := c.Helper.Email.GetHeader(models.TO); len(to) > 0 {
		c.Buffer.Write(fmt.Sprintf("To: %s\r\n", strings.Join(to, ", ")))
	}

	if cc := c.Helper.Email.GetHeader(models.CC); len(cc) > 0 {
		c.Buffer.Write(fmt.Sprintf("Cc: %s\r\n", strings.Join(cc, ", ")))
	}

	c.Buffer.Write(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	c.Buffer.Write("\r\n")

	c.Buffer.Write(c.Helper.Email.GetFirstHeader(models.BODY))
	c.Buffer.Write("\r\n.\r\n")

	finalMsg := c.Buffer.Get()

	if err := c.writeFromConn(finalMsg); err != nil {
		return err
	}

	if _, _, err := c.readFromConn(OK); err != nil {
		return err
	}

	c.Buffer.Reset()
	return nil
}

func (c *SMTPClient) SendMail() error {
	if err := c.from(); err != nil {
		return err
	}

	if err := c.to(); err != nil {
		return err
	}

	if err := c.data(); err != nil {
		return err
	}

	if err := c.quit(); err != nil {
		return err
	}

	return nil
}
