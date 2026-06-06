package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore([]byte("container-orchestrator-session-secret-2024"))

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session, _ := Store.Get(c.Request, "orchestrator-session")
		userID, ok := session.Values["user_id"]
		if !ok || userID == nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Set("user_id", userID)
		c.Set("username", session.Values["username"])
		c.Next()
	}
}

func SetSession(c *gin.Context, userID int64, username string) error {
	session, _ := Store.Get(c.Request, "orchestrator-session")
	session.Values["user_id"] = userID
	session.Values["username"] = username
	return session.Save(c.Request, c.Writer)
}

func ClearSession(c *gin.Context) error {
	session, _ := Store.Get(c.Request, "orchestrator-session")
	session.Values["user_id"] = nil
	session.Values["username"] = nil
	return session.Save(c.Request, c.Writer)
}