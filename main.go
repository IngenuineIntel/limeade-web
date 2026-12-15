package main

import (
	"embed"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"

	db "limeade-web/database"
	"limeade-web/api"
	c "limeade-web/config"
	
)

//go:embed static
var staticDir embed.FS

func registerStaticRoutes(r *gin.Engine) error {
	/* Registers static file system */

	fs, err := static.EmbedFolder(staticDir, "static")
	if err != nil {
		return err
	}

	// constant etag and immutable cache
	etag := `"` + strconf.FormatInt(time.Now().UnixNano(), 36) + `"`
	r.Use(func(c *gin.Context) {
		if fs.Exists("/", c.Request.URL.Path) {
			c.Header("Cache-Control", "immutable")
			c.Header("ETag", etag)
		}
		c.Next()
	})

	r.Use(static.Server("/", fs))
	return nil
}

func main() {
	c.Init()
	err := db.Init()
	if err != nil {
		panic(err)
	}

	r := gin.Default()
	r.Use(sessions.Sessions("auth_token", db.Store))

	err := registerStaticRoutes(r)
	if err != nil {
		panic(err)
	}

	api.Register(r)

	err := r.Run(fmt.Sprintf(":%s", c.Config.Port))
	panic(err)
}







