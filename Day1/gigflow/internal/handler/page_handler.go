package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/samjakes/gigflow/internal/model"
)

func HomePage(c *fiber.Ctx) error {
	gigs := []model.Gig{
		{
			ID:          "1",
			Title:       "Scalable Backend Systems & SaaS Architecture",
			Description: "Enterprise-grade Go backend infrastructure, microservices, real-time systems and production-ready SaaS platforms.",
			Price:       1200,
			Currency:    "USD",
			Freelancer:  "Sam Jakes",
			Category:    "Backend",
		},
		{
			ID:          "2",
			Title:       "Creative Brand Design & Visual Identity",
			Description: "Premium branding, UI/UX design and complete visual systems that make businesses stand out.",
			Price:       380,
			Currency:    "USD",
			Freelancer:  "Treasure Gabriel",
			Category:    "Design",
		},
		{
			ID:          "3",
			Title:       "High-Performance Mobile Applications",
			Description: "Native Android & iOS apps with modern architecture, beautiful UX and excellent performance.",
			Price:       650,
			Currency:    "USD",
			Freelancer:  "Odeh Gabriel",
			Category:    "Mobile",
		},
		{
			ID:          "4",
			Title:       "Strategic Content & Brand Copywriting",
			Description: "Compelling storytelling, conversion-focused copy and powerful brand voice across all platforms.",
			Price:       280,
			Currency:    "USD",
			Freelancer:  "Emmanuella Rapheal",
			Category:    "Content",
		},
	}

	return c.Render("index", fiber.Map{
		"Gigs": gigs,
	})
}
