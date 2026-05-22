package route

import (
	"combat-im/internal/chat"
	"combat-im/internal/gateway"
	"combat-im/internal/middleware"
	"combat-im/internal/user"
	"embed"
	"github.com/gin-gonic/gin"
	"io/fs"
	"log"
	"net/http"
)

func Setup(r *gin.Engine, staticFS embed.FS) {
	r.Use(middleware.AuthMiddleware())

	r.POST("/api/v1/auth/register", user.Register)
	r.POST("/api/v1/auth/login", user.Login)

	r.POST("/api/v1/groups", user.CreateGroup)
	r.GET("/api/v1/groups/:id", user.GetGroup)
	r.POST("/api/v1/groups/:id/members", user.AddGroupMember)

	r.GET("/api/v1/messages/history", chat.GetHistory)
	r.GET("/api/v1/messages/offline", chat.GetOffline)

	r.GET("/ws", func(c *gin.Context) {
		gateway.HandleWS(c.Writer, c.Request)
	})

	r.POST("/api/v1/push", func(c *gin.Context) {
		var req struct {
			UID int64  `json:"uid"`
			Msg string `json:"msg"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}
		ok := gateway.DefaultHub.PushToUser(req.UID, []byte(req.Msg))
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not online"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 0})
	})

	subFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("static fs: %v", err)
	}
	r.StaticFS("/static", http.FS(subFS))
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/static/index.html")
	})
}
