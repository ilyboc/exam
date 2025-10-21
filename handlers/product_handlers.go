package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ilyboc/exam/data"
	"ilyboc/exam/logger"
	"ilyboc/exam/models"
	"ilyboc/exam/services"
)

type ProductHandler struct {
	storage   data.ProductStorage
	logger    *logger.Logger
	s3Service *services.S3Service
}

// Utility functions
func (h *ProductHandler) writeJSONResponse(w http.ResponseWriter, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode response", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return err
	}
	return nil
}

func (h *ProductHandler) handleStorageError(w http.ResponseWriter, err error, context string) bool {
	if err != nil {
		if err == data.ErrProductNotFound {
			http.Error(w, context, http.StatusNotFound)
			return true
		}
		h.logger.Error(context, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return true
	}
	return false
}

func (h *ProductHandler) parseID(w http.ResponseWriter, idStr string) (int, bool) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Error("Invalid ID format", err)
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func (h *ProductHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	order := r.URL.Query().Get("order")
	categoryStr := r.URL.Query().Get("category")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	var category *int
	if categoryStr != "" {
		categoryInt, ok := h.parseID(w, categoryStr)
		if !ok {
			return
		}
		category = &categoryInt
	}

	// Parse limit with default value
	limit := 30 // default limit
	if limitStr != "" {
		parsedLimit, ok := h.parseID(w, limitStr)
		if !ok {
			return
		}
		limit = parsedLimit
	}

	// Parse offset with default value
	offset := 0 // default offset
	if offsetStr != "" {
		parsedOffset, ok := h.parseID(w, offsetStr)
		if !ok {
			return
		}
		offset = parsedOffset
	}

	// Call SearchProducts - query parameter is optional (can be empty)
	products, err := h.storage.SearchProducts(query, order, category, limit, offset)
	if h.handleStorageError(w, err, "Failed to get products") {
		return
	}
	if h.writeJSONResponse(w, products) == nil {
		h.logger.Info("Successfully served products")
	}
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/products/"):]

	// Skip if path is empty or is a known endpoint
	if idStr == "" || idStr == "search/" || idStr == "create/" {
		http.NotFound(w, r)
		return
	}

	id, ok := h.parseID(w, idStr)
	if !ok {
		return
	}

	product, err := h.storage.GetProductByID(id)
	if h.handleStorageError(w, err, "Failed to get product by ID") {
		return
	}
	if h.writeJSONResponse(w, product) == nil {
		h.logger.Info("Successfully served product with ID: " + idStr)
	}
}

func (h *ProductHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.storage.GetAllCategories()
	if h.handleStorageError(w, err, "Failed to get categories") {
		return
	}
	if h.writeJSONResponse(w, categories) == nil {
		h.logger.Info("Successfully served categories")
	}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body FIRST before setting up SSE
	contentType := r.Header.Get("Content-Type")
	var requestData struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Price       float64  `json:"price"`
		Images      []string `json:"images"`
		Category    string   `json:"category"`
		Rating      float64  `json:"rating"`
	}

	if strings.Contains(contentType, "multipart/form-data") {
		// Parse multipart form data
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32 MB max
			h.logger.Error("Failed to parse multipart form", err)
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		// Extract form values
		requestData.Name = r.FormValue("name")
		requestData.Description = r.FormValue("description")

		if priceStr := r.FormValue("price"); priceStr != "" {
			if price, err := strconv.ParseFloat(priceStr, 64); err == nil {
				requestData.Price = price
			}
		}

		if ratingStr := r.FormValue("rating"); ratingStr != "" {
			if rating, err := strconv.ParseFloat(ratingStr, 64); err == nil {
				requestData.Rating = rating
			}
		}

		requestData.Category = r.FormValue("category")

		// Handle file uploads (images field)
		if r.MultipartForm != nil && r.MultipartForm.File != nil {
			files := r.MultipartForm.File["images"]
			for _, fileHeader := range files {
				// Read the uploaded file
				file, err := fileHeader.Open()
				if err != nil {
					h.logger.Error("Failed to open uploaded file", err)
					continue
				}
				defer file.Close()

				// Read file contents
				fileBytes := make([]byte, fileHeader.Size)
				if _, err := file.Read(fileBytes); err != nil {
					h.logger.Error("Failed to read uploaded file", err)
					continue
				}

				// Convert to base64 (to match the expected format for S3 upload)
				base64String := "data:" + fileHeader.Header.Get("Content-Type") + ";base64," +
					base64.StdEncoding.EncodeToString(fileBytes)
				requestData.Images = append(requestData.Images, base64String)
			}
		}

	} else {
		// Parse JSON request body
		if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
			h.logger.Error("Failed to decode request body", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
	}

	// Now set up SSE headers after parsing the request
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Flush immediately to establish SSE connection
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	// Helper function to send SSE events
	sendEvent := func(eventType, data string) {
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data)
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}

	// Validate required fields
	if requestData.Name == "" {
		errorData, _ := json.Marshal(map[string]string{"error": "Product name is required"})
		sendEvent("error", string(errorData))
		return
	}
	if requestData.Price <= 0 {
		errorData, _ := json.Marshal(map[string]string{"error": "Product price must be greater than 0"})
		sendEvent("error", string(errorData))
		return
	}

	// Send initial progress
	sendEvent("progress", `{"message":"Creating product...","step":"product_creation"}`)

	// Create Product model
	product := &models.Product{
		Title:       requestData.Name,
		Description: &requestData.Description,
		Price:       &requestData.Price,
		Rating:      &requestData.Rating,
	}

	// Parse category if provided
	if requestData.Category != "" {
		categoryID, err := strconv.Atoi(requestData.Category)
		if err == nil {
			product.CategoryID = &categoryID
		}
	}

	// Set default stock
	defaultStock := 100
	product.Stock = &defaultStock

	// Set availability status
	availabilityStatus := "In Stock"
	product.AvailabilityStatus = &availabilityStatus

	// Create product in database (without images first)
	if err := h.storage.CreateProduct(product); err != nil {
		h.logger.Error("Failed to create product", err)
		errorData, _ := json.Marshal(map[string]string{"error": "Failed to create product"})
		sendEvent("error", string(errorData))
		return
	}

	sendEvent("progress", `{"message":"Product created successfully","step":"product_created","product_id":`+strconv.Itoa(product.ID)+`}`)

	// Upload images to S3 and send progress for each
	var imagesToUpload []string
	if len(requestData.Images) > 0 {
		imagesToUpload = requestData.Images
	}

	totalImages := len(imagesToUpload)
	uploadedURLs := []string{}

	if h.s3Service != nil && totalImages > 0 {
		for i, base64Image := range imagesToUpload {
			if base64Image == "" {
				continue
			}

			// Send upload start event
			progressData, _ := json.Marshal(map[string]interface{}{
				"message":    fmt.Sprintf("Uploading image %d of %d...", i+1, totalImages),
				"step":       "uploading_image",
				"index":      i,
				"total":      totalImages,
				"product_id": product.ID,
			})
			sendEvent("progress", string(progressData))

			// Upload to S3
			timestamp := time.Now().UnixNano()
			filename := fmt.Sprintf("products/%d_%d.jpg", product.ID, timestamp)
			imageURL, err := h.s3Service.UploadBase64Image(base64Image, filename)

			if err != nil {
				h.logger.Error(fmt.Sprintf("Failed to upload image %d", i), err)
				errorData, _ := json.Marshal(map[string]interface{}{
					"error":   fmt.Sprintf("Failed to upload image %d", i+1),
					"index":   i,
					"message": err.Error(),
				})
				sendEvent("image_upload_error", string(errorData))
				continue
			}

			uploadedURLs = append(uploadedURLs, imageURL)

			// Save image to database
			productImage := &models.ProductImage{
				ProductID: product.ID,
				ImageURL:  &imageURL,
			}
			if err := h.storage.CreateProductImage(productImage); err != nil {
				h.logger.Error("Failed to create product image in database", err)
			}

			// Send success event for this image
			successData, _ := json.Marshal(map[string]interface{}{
				"message":    fmt.Sprintf("Image %d uploaded successfully", i+1),
				"step":       "image_uploaded",
				"index":      i,
				"total":      totalImages,
				"image_url":  imageURL,
				"product_id": product.ID,
			})
			sendEvent("image_uploaded", string(successData))

			// Small delay between uploads to show progress
			time.Sleep(100 * time.Millisecond)
		}

		// Update product thumbnail with first uploaded image
		if len(uploadedURLs) > 0 {
			product.Thumbnail = &uploadedURLs[0]
			if err := h.storage.UpdateProduct(product); err != nil {
				h.logger.Error("Failed to update product thumbnail", err)
			}
		}
	} else {
		// No S3 service configured, use provided URLs directly
		for _, imageURL := range imagesToUpload {
			if imageURL != "" {
				productImage := &models.ProductImage{
					ProductID: product.ID,
					ImageURL:  &imageURL,
				}
				if err := h.storage.CreateProductImage(productImage); err != nil {
					h.logger.Error("Failed to create product image", err)
				}
				uploadedURLs = append(uploadedURLs, imageURL)
			}
		}

		if len(uploadedURLs) > 0 {
			product.Thumbnail = &uploadedURLs[0]
			if err := h.storage.UpdateProduct(product); err != nil {
				h.logger.Error("Failed to update product thumbnail", err)
			}
		}
	}

	// Send final completion event
	completeData, _ := json.Marshal(map[string]interface{}{
		"success":      true,
		"message":      "Product created successfully with all images",
		"product_id":   product.ID,
		"title":        product.Title,
		"price":        product.Price,
		"images_count": len(uploadedURLs),
		"images":       uploadedURLs,
	})
	sendEvent("complete", string(completeData))

	h.logger.Info("Successfully created product with ID: " + strconv.Itoa(product.ID))
}

func NewProductHandler(storage data.ProductStorage, log *logger.Logger, s3Svc *services.S3Service) *ProductHandler {
	return &ProductHandler{
		storage:   storage,
		logger:    log,
		s3Service: s3Svc,
	}
}
