package config

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/nedpals/supabase-go"
)

var (
	SupabaseUrl        string
	SupabaseKey        string
	SupabaseServiceKey string
	JWTSecret          string
	Client             *supabase.Client
	AdminClient        *supabase.Client
)

// LoadConfig loads environment variables
func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	SupabaseUrl = os.Getenv("SUPABASE_URL")
	SupabaseKey = os.Getenv("SUPABASE_KEY")
	SupabaseServiceKey = os.Getenv("SUPABASE_SERVICE_KEY")
	// Use JWT_SECRET for verifying tokens locally, or get it from Supabase settings
	JWTSecret = os.Getenv("JWT_SECRET")

	if SupabaseUrl == "" || SupabaseKey == "" {
		log.Fatal("SUPABASE_URL or SUPABASE_KEY not set in .env")
	}

	if JWTSecret == "" {
		log.Println("Warning: JWT_SECRET not set")
	}

	// Increase default HTTP client timeout to handle slow connections
	// This affects the supabase-go client if it uses the default transport
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		t.TLSHandshakeTimeout = 60 * time.Second
		t.ResponseHeaderTimeout = 60 * time.Second
	}
	http.DefaultClient.Timeout = 90 * time.Second

	Client = supabase.CreateClient(SupabaseUrl, SupabaseKey)

	// If Service Key is available, create AdminClient
	if SupabaseServiceKey != "" {
		log.Println("Initializing Supabase Admin Client with Service Key")
		AdminClient = supabase.CreateClient(SupabaseUrl, SupabaseServiceKey)
	} else {
		log.Println("Warning: No SUPABASE_SERVICE_KEY found, falling back to Anon Key")
		// Fallback to regular client if no service key (might fail RLS)
		AdminClient = Client
	}
}
