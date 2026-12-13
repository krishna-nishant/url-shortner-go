package handlers

import (
	"math/rand"
	"net/http"
	neturl "net/url"
	"strings"

	"urlshortener/db"

	"github.com/gin-gonic/gin"
)

// URLHandler handles URL-related HTTP requests
type URLHandler struct {
	Store *db.MemoryStore
}

// HomePage renders the home page
func (h *URLHandler) HomePage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "URL Shortener",
	})
}

// CreateShortURL creates a shortened URL
func (h *URLHandler) CreateShortURL(c *gin.Context) {
	var urlRequest struct {
		Original string `json:"original" binding:"required"`
	}

	if err := c.ShouldBindJSON(&urlRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only accept absolute http(s) URLs. Anything else (for example
	// javascript: URLs) would end up as a clickable link in the public
	// "Recent URLs" list.
	original := strings.TrimSpace(urlRequest.Original)
	parsed, err := neturl.Parse(original)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || len(original) > 2048 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please enter a valid http or https URL"})
		return
	}

	// Generate a short code that is not already in use
	shortCode := generateShortURL()
	for {
		if _, exists := h.Store.GetByShortURL(shortCode); !exists {
			break
		}
		shortCode = generateShortURL()
	}

	// Create URL object
	newURL := db.URL{
		Original: original,
		Short:    shortCode,
	}

	// Save to store
	savedURL := h.Store.SaveURL(newURL)

	c.JSON(http.StatusOK, savedURL)
}

// RedirectToOriginal redirects from a short URL to the original URL
func (h *URLHandler) RedirectToOriginal(c *gin.Context) {
	shortURL := c.Param("shortURL")

	url, exists := h.Store.GetByShortURL(shortURL)
	if !exists {
		c.HTML(http.StatusNotFound, "404.html", nil)
		return
	}

	// Update click count
	h.Store.UpdateClickCount(shortURL)

	// Redirect to original URL. Use a temporary redirect: browsers cache
	// 301 responses and would skip this handler (and the click count) on
	// later visits.
	c.Redirect(http.StatusFound, url.Original)
}

// GetAllURLs returns all shortened URLs
func (h *URLHandler) GetAllURLs(c *gin.Context) {
	urlList := h.Store.GetAllURLs()
	c.JSON(http.StatusOK, urlList)
}

// generateShortURL generates a random short URL
func generateShortURL() string {
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := ""
	for i := 0; i < 6; i++ {
		result += string(chars[rand.Intn(len(chars))])
	}
	return result
}
