package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"ilyboc/exam/data"
	"ilyboc/exam/handlers"
	"ilyboc/exam/logger"
	"ilyboc/exam/services"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func initializeLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("product.log")
	// logInstance.Error("Hello from the Error system", nil)
	if err != nil {
		log.Fatalf("Failed to initialice logger $v", err)
	}
	return logInstance
}

func main() {
	logInstance := initializeLogger()

	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found or failed to load: %v", err)
	}

	// Database connection
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		log.Fatalf("DATABASE_URL not set in environment")
	}
	db, err := sql.Open("mysql", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Data Repository for Products
	productRepo, err := data.NewProductRepository(db, logInstance)
	if err != nil {
		log.Fatalf("Failed to initialize productrepository")
	}

	// Initialize S3 Service (optional - will gracefully handle if not configured)
	var s3Service *services.S3Service
	awsAccessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	awsSecretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	awsBucket := os.Getenv("AWS_S3_BUCKET")
	awsRegion := os.Getenv("AWS_REGION")

	if awsAccessKey != "" && awsSecretKey != "" && awsBucket != "" && awsRegion != "" {
		s3Service, err = services.NewS3Service(awsAccessKey, awsSecretKey, awsBucket, awsRegion, logInstance)
		if err != nil {
			log.Printf("Warning: Failed to initialize S3 service: %v", err)
			logInstance.Error("Failed to initialize S3 service", err)
		} else {
			logInstance.Info("S3 service initialized successfully")
		}
	} else {
		log.Printf("S3 credentials not configured - image uploads will use provided URLs")
	}

	// Initialize Account Repository for Users
	// accountRepo, err := data.NewAccountRepository(db, logInstance)
	// if err != nil {
	// 	log.Fatal("Failed to initialize account repository")
	// }

	productHandler := handlers.NewProductHandler(productRepo, logInstance, s3Service)
	analyticsHandler := handlers.NewAnalyticsHandler(logInstance)
	// accountHandler := handlers.NewAccountHandler(accountRepo, logInstance)

	// Register more specific routes first
	http.HandleFunc("/api/products/search/", productHandler.SearchProducts)
	http.HandleFunc("/api/products/create/", productHandler.CreateProduct)
	http.HandleFunc("/api/categories/", productHandler.GetCategories)
	http.HandleFunc("/api/analytics/", analyticsHandler.GetAnalytics)
	// Register generic route last
	http.HandleFunc("/api/products/", productHandler.GetProduct) // api/products/140
	// http.HandleFunc("/api/account/register/", accountHandler.Register)
	// http.HandleFunc("/api/account/authenticate/", accountHandler.Authenticate)

	// http.Handle("/api/account/favorites/",
	// 	accountHandler.AuthMiddleware(http.HandlerFunc(accountHandler.GetFavorites)))

	// http.Handle("/api/account/watchlist/",
	// 	accountHandler.AuthMiddleware(http.HandlerFunc(accountHandler.GetWatchlist)))

	// http.Handle("/api/account/save-to-collection/",
	// 	accountHandler.AuthMiddleware(http.HandlerFunc(accountHandler.SaveToCollection)))

	// Web Authentication - Passkeys
	// WebAuthn Handlers
	// wconfig := &webauthn.Config{
	// 	RPDisplayName: "ReelingIt",
	// 	RPID:          "localhost",
	// 	RPOrigins:     []string{"http://localhost:8080"},
	// }

	// var webAuthnManager *webauthn.WebAuthn

	// if webAuthnManager, err = webauthn.New(wconfig); err != nil {
	// 	logInstance.Error("Error creating WebAuthn", err)
	// }

	// if err != nil {
	// 	logInstance.Error("Error initialing Passkey engine", err)
	// }

	// passkeyRepo := data.NewPasskeyRepository(db, *logInstance)
	// webAuthnHandler := handlers.NewWebAuthnHandler(passkeyRepo, logInstance, webAuthnManager)
	// // Needs User Authentication (for passkey registration)
	// http.Handle("/api/passkey/registration-begin",
	// 	accountHandler.AuthMiddleware(http.HandlerFunc(webAuthnHandler.WebAuthnRegistrationBeginHandler)))
	// http.Handle("/api/passkey/registration-end",
	// 	accountHandler.AuthMiddleware(http.HandlerFunc(webAuthnHandler.WebAuthnRegistrationEndHandler)))
	// // No need for User Authentication before
	// http.HandleFunc("/api/passkey/authentication-begin", webAuthnHandler.WebAuthnAuthenticationBeginHandler)
	// http.HandleFunc("/api/passkey/authentication-end", webAuthnHandler.WebAuthnAuthenticationEndHandler)

	catchAllClientRoutesHandler := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./public/index.html")
	}

	// SSR for the product details
	// http.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
	// 	if strings.Count(r.URL.Path, "/") == 2 && strings.HasPrefix(r.URL.Path, "/products/") {
	// 		handlers.SSRProductDetailsHandler(productRepo, logInstance)(w, r)
	// 	} else {
	// 		catchAllClientRoutesHandler(w, r)
	// 	}
	// })

	// Catch All
	http.HandleFunc("/products", catchAllClientRoutesHandler)

	http.HandleFunc("/products/", catchAllClientRoutesHandler)

	http.HandleFunc("/account/", catchAllClientRoutesHandler)

	// Handler for static files (frontend)
	http.Handle("/", http.FileServer(http.Dir("public")))
	fmt.Println("Serving the files")

	const addr = ":8777"
	err = http.ListenAndServe(addr, nil)
	if err != nil {
		log.Fatalf("Server failed: %v", err)
		logInstance.Error("Server failed", err)
	}

}
