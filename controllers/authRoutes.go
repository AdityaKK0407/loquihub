package controllers

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AdityaKK0407/loquihub/helpers"
	"github.com/AdityaKK0407/loquihub/models"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func HandleLogin(c *gin.Context) {
	var login Login
	if err := c.ShouldBindJSON(&login); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if login.Username == "" || login.Password == "" {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	success, err := models.DBLogin(login.Username, login.Password)
	if err != nil {
		serverError(c, "HandleLogin", err)
		return
	}
	if !success {
		c.JSON(http.StatusUnauthorized, nil)
		return
	}

	session := sessions.Default(c)
	session.Set("username", login.Username)
	if err := session.Save(); err != nil {
		serverError(c, "HandleLogin session", err)
		return
	}

	c.JSON(http.StatusOK, nil)
}

func ForgotPassword(c *gin.Context) {
	var username Username
	if err := c.ShouldBindJSON(&username); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if username.Username == "" {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	exists, err := models.UsernameExists(username.Username)
	if err != nil {
		serverError(c, "ForgotPassword", err)
		return
	}

	if !exists {
		time.Sleep(350 * time.Millisecond)
		c.JSON(http.StatusOK, nil)
		return
	}

	email, err := models.GetEmail(username.Username)
	if err != nil {
		serverError(c, "ForgotPassword email", err)
		return
	}

	otp, err := helpers.GenerateRandomOTP()
	if err != nil {
		serverError(c, "ForgotPassword otp", err)
		return
	}

	if err = models.StoreOTP(username.Username, otp); err != nil {
		serverError(c, "ForgotPassword redis", err)
		return
	}

	if err = helpers.SendEmail(email, otp); err != nil {
		serverError(c, "ForgotPassword send", err)
		return
	}

	c.JSON(http.StatusOK, nil)
}

func VerifyEmailAuth(c *gin.Context) {
	var auth OTPAuth
	if err := c.ShouldBindJSON(&auth); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if auth.Username == "" || auth.Code == "" {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	verified, err := models.GetOTP(auth.Username, auth.Code)
	if err != nil {
		if verified {
			c.JSON(http.StatusGone, nil)
			return
		}
		serverError(c, "VerifyEmailAuth", err)
		return
	}

	if !verified {
		c.JSON(http.StatusUnauthorized, nil)
		return
	}

	if err = models.ClearOTP(auth.Username); err != nil {
		serverError(c, "VerifyEmailAuth clear", err)
		return
	}

	session := sessions.Default(c)
	session.Set("username", auth.Username)
	if err := session.Save(); err != nil {
		serverError(c, "VerifyEmailAuth session", err)
		return
	}

	c.JSON(http.StatusOK, nil)
}

func HandleRegister(c *gin.Context) {
	var register Register
	if err := c.ShouldBindJSON(&register); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if register.Username == "" || register.Email == "" || utf8.RuneCountInString(register.Username) > 50 {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if !helpers.ValidPassword(register.Password) {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	register.Email = strings.ToLower(register.Email)

	if !helpers.ValidEmail(register.Email) {
		c.JSON(http.StatusUnprocessableEntity, nil)
		return
	}

	success, err := models.DBRegister(register.Username, register.Password, register.Email)
	if err != nil {
		serverError(c, "HandleRegister", err)
		return
	}
	if !success {
		c.JSON(http.StatusConflict, nil)
		return
	}

	session := sessions.Default(c)
	session.Set("username", register.Username)
	if err := session.Save(); err != nil {
		serverError(c, "HandleRegister session", err)
		return
	}

	c.JSON(http.StatusOK, nil)
}

func LogoutUser(c *gin.Context) {
	session := sessions.Default(c)

	session.Clear()
	session.Options(sessions.Options{
		Path:     "/",
		Domain:   "",
		MaxAge:   -1,
		Secure:   false,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	if err := session.Save(); err != nil {
		serverError(c, "LogoutUser", err)
		return
	}

	c.JSON(http.StatusOK, nil)
}
