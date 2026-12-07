package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func TestHomePageRendersCurrentOffers(t *testing.T) {
	engine := html.New("../../web/templates", ".html")
	app := fiber.New(fiber.Config{Views: engine})
	app.Get("/", HomePage)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("request home page: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("home page status = %d, want %d", response.StatusCode, http.StatusOK)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read home page response: %v", err)
	}

	page := string(body)
	for _, offer := range []string{
		"Scalable Backend Systems &amp; SaaS Architecture",
		"Creative Brand Design &amp; Visual Identity",
		"High-Performance Mobile Applications",
		"Strategic Content &amp; Brand Copywriting",
		"Sam Jakes",
		"Treasure Gabriel",
		"Odeh Gabriel",
		"Emmanuella Rapheal",
	} {
		if !strings.Contains(page, offer) {
			t.Errorf("home page is missing %q", offer)
		}
	}

	if strings.Contains(page, "{{") {
		t.Error("home page contains an unrendered template action")
	}
}
