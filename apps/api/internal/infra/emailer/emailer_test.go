package emailer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSend(t *testing.T) {
	t.Run("should send rendered template to recipient", func(t *testing.T) {
		var sent struct {
			From    string   `json:"from"`
			To      []string `json:"to"`
			Subject string   `json:"subject"`
			HTML    string   `json:"html"`
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer api-key", r.Header.Get("Authorization"))
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
			_, _ = w.Write([]byte(`{"id":"email-id"}`))
		}))
		defer server.Close()

		sender := NewSender(Config{APIKey: "api-key", From: "Mellow <noreply@mellow.test>"})
		sender.client.BaseURL, _ = url.Parse(server.URL + "/")

		err := sender.Send(context.Background(), Message{
			To:       "user@mellow.test",
			Template: emailVerificationTemplate,
			Data:     struct{ Code string }{Code: "123456"},
		})

		require.NoError(t, err)
		assert.Equal(t, "Mellow <noreply@mellow.test>", sent.From)
		assert.Equal(t, []string{"user@mellow.test"}, sent.To)
		assert.Equal(t, "Verify your email address | Mellow", sent.Subject)
		assert.Contains(t, sent.HTML, "123456")
	})

	t.Run("should return error when provider rejects email", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"statusCode":422,"name":"validation_error","message":"invalid recipient"}`))
		}))
		defer server.Close()

		sender := NewSender(Config{APIKey: "api-key", From: "Mellow <noreply@mellow.test>"})
		sender.client.BaseURL, _ = url.Parse(server.URL + "/")

		err := sender.Send(context.Background(), Message{
			To:       "user@mellow.test",
			Template: emailVerificationTemplate,
			Data:     struct{ Code string }{Code: "123456"},
		})

		assert.Error(t, err)
	})

	t.Run("should return error when template is unknown", func(t *testing.T) {
		sender := NewSender(Config{APIKey: "api-key", From: "Mellow <noreply@mellow.test>"})

		err := sender.Send(context.Background(), Message{
			To:       "user@mellow.test",
			Template: "unknown",
		})

		assert.ErrorIs(t, err, errUnknownTemplate)
	})

	t.Run("should return error when data does not match template", func(t *testing.T) {
		sender := NewSender(Config{APIKey: "api-key", From: "Mellow <noreply@mellow.test>"})

		err := sender.Send(context.Background(), Message{
			To:       "user@mellow.test",
			Template: emailVerificationTemplate,
			Data:     struct{ Name string }{Name: "user"},
		})

		assert.ErrorContains(t, err, "render template")
	})
}
