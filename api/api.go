package api

import (
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/sessions"
	gormsessions "github.com/gin-contrib/sessions/gorm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

var Store gormsessions.Store

func Register(r *gin.Engine) error {
	/* Registers all API routes */
	// TODO

	return nil
}

