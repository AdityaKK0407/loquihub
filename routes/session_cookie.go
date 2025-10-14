package routes

import (
	"encoding/hex"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"os"
	"time"
)

func DefineCookie(router *gin.Engine) {
	auth := os.Getenv("SESSION_KEY")
	authKey, err := hex.DecodeString(auth)
	if err != nil {
		log.Fatal(err)
	}

	store := cookie.NewStore(authKey)
	store.Options(sessions.Options{
		Path:     "/",
		Domain:   "",
		MaxAge:   int(6 * time.Hour),
		Secure:   false,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	router.Use(sessions.Sessions("loquihub", store))
}
