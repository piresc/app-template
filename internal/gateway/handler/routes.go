package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/piresc/gokit/middleware"

	usersv1 "github.com/piresc/app-template/proto/users/v1"
	widgetv1 "github.com/piresc/app-template/proto/widget/v1"
)

// RegisterRoutes wires all gateway HTTP routes onto engine.
func RegisterRoutes(
	engine *gin.Engine,
	mw *middleware.Middleware,
	jwtSecret string,
	users usersv1.UsersServiceClient,
	widget widgetv1.WidgetServiceClient,
) {
	usersH := NewUsersHandler(users)
	widgetH := NewWidgetHandler(widget)
	healthH := NewDeepHealthHandler(users, widget)

	// Deep health — public, no auth.
	engine.GET("/health/deep", healthH.DeepHealth)

	// PUBLIC — no auth required.
	pub := engine.Group("")
	pub.POST("/auth/otp/request", usersH.RequestOTP)
	pub.POST("/auth/otp/verify", usersH.VerifyOTP)

	// USER — any authenticated caller.
	usr := engine.Group("", mw.JWTAuth(jwtSecret))
	usr.GET("/users/me", usersH.GetMe)
	usr.PUT("/users/me", usersH.UpdateMe)
	usr.POST("/widgets", widgetH.Create)
	usr.GET("/widgets", widgetH.List)
	usr.GET("/widgets/:id", widgetH.Get)

	// ADMIN — authenticated + admin role.
	admin := engine.Group("", mw.JWTAuth(jwtSecret), mw.RequireRole("admin"))
	admin.PUT("/users/:id", usersH.Update)
	admin.PUT("/widgets/:id", widgetH.Update)
}
