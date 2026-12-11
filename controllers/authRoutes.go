package controllers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/AdityaKK0407/loquihub/helpers"
	"github.com/AdityaKK0407/loquihub/models"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func HandleLogin(c *gin.Context) {
	var login Login
	c.BindJSON(&login)

	if login.Username == "" || login.Password == "" {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	success, err := models.DBLogin(login.Username, login.Password)

	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	if !success {
		c.JSON(http.StatusUnauthorized, nil)
		return
	}

	session := sessions.Default(c)
	session.Set("username", login.Username)
	session.Save()

	c.JSON(http.StatusOK, nil)
}

func ForgotPassword(c *gin.Context) {
	var username Username
	c.Bind(&username)

	if username.Username == "" {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	exists, err := models.UsernameExists(username.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)

		return
	}

	if !exists {
		time.Sleep(350 * time.Millisecond)
		c.JSON(http.StatusOK, nil)
		return
	}

	email, err := models.GetEmail(username.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)

		return
	}

	otp, err := helpers.GenerateRandomOTP()
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	if err = models.StoreOTP(username.Username, otp); err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	if err = helpers.SendEmail(email, otp); err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, nil)
}

func VerifyEmailAuth(c *gin.Context) {
	var auth OTPAuth

	c.Bind(&auth)

	verified, err := models.GetOTP(auth.Username, auth.Code)
	if err != nil {
		if verified {
			c.JSON(http.StatusGone, nil)
			return
		} else {
			c.JSON(http.StatusInternalServerError, nil)
			return
		}
	}

	if !verified {
		c.JSON(http.StatusUnauthorized, nil)
		return
	}

	if err = models.ClearOTP(auth.Username); err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	session := sessions.Default(c)
	session.Set("username", auth.Username)
	session.Save()

	c.JSON(http.StatusOK, nil)
}

func HandleRegister(c *gin.Context) {
	var register Register
	c.BindJSON(&register)

	if register.Username == "" || register.Email == "" {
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
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	if !success {
		c.JSON(http.StatusConflict, nil)
		return
	}

	session := sessions.Default(c)
	session.Set("username", register.Username)
	session.Save()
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
	session.Save()

	c.JSON(200, nil)
}
