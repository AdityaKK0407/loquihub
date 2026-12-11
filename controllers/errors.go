package controllers

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func serverError(c *gin.Context, where string, err error) {
	log.Printf("%s: %v", where, err)

	var netErr net.Error
	var connectErr *pgconn.ConnectError
	if errors.As(err, &netErr) || errors.As(err, &connectErr) || errors.Is(err, context.DeadlineExceeded) {
		c.JSON(http.StatusServiceUnavailable, nil)
		return
	}
	c.JSON(http.StatusInternalServerError, nil)
}
