package router

import (
	"le0lvj/backend/internal/handler"
	"le0lvj/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Register sets up all API routes.
func Register(r *gin.Engine) {
	// Global middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Auth
		auth := v1.Group("/auth")
		{
			auth.POST("/send-code", handler.SendCode)
			auth.POST("/login", handler.Login)
			auth.POST("/refresh", handler.RefreshToken)
			auth.POST("/logout", handler.Logout)
		}

		// User
		user := v1.Group("/user")
		{
			user.GET("/profile", handler.GetUserProfile)
			user.PUT("/profile", handler.UpdateUserProfile)
			user.GET("/member-card", handler.GetMemberCard)
			user.POST("/member-card/activate", handler.ActivateMemberCard)
			user.POST("/member-card/renew", handler.RenewMemberCard)
			user.GET("/reviews", handler.GetUserReviews)
			user.GET("/notifications", handler.GetUserNotifications)
			user.GET("/footprint", handler.GetUserFootprint)
		}

		// Trips
		trips := v1.Group("/trips")
		{
			trips.GET("", handler.ListTrips)
			trips.GET("/:id", handler.GetTripDetail)
			trips.POST("", handler.CreateTrip)
			trips.POST("/:id/cancel", handler.CancelTrip)
			trips.GET("/:id/nodes", handler.ListTripNodes)
			trips.GET("/:id/photos", handler.ListTripPhotos)
		}

		// Activities
		activities := v1.Group("/activities")
		{
			activities.GET("", handler.ListActivities)
			activities.GET("/:id", handler.GetActivityDetail)
			activities.POST("/:id/signup", handler.SignupActivity)
		}

		// Reviews
		reviews := v1.Group("/reviews")
		{
			reviews.POST("", handler.CreateReview)
		}

		// Tools
		tools := v1.Group("/tools")
		{
			tools.GET("", handler.ListTools)
			tools.POST("/borrow", handler.BorrowTool)
		}

		// Referral
		referral := v1.Group("/referral")
		{
			referral.GET("/info", handler.GetReferralInfo)
			referral.POST("/bind", handler.BindReferral)
		}

		// Butler
		butler := v1.Group("/butler")
		{
			butler.GET("/profile", handler.GetButlerProfile)
			butler.GET("/today-stats", handler.GetButlerTodayStats)
			butler.GET("/orders", handler.ListButlerOrders)
			butler.PUT("/orders/:id/accept", handler.AcceptOrder)
			butler.PUT("/orders/:id/reject", handler.RejectOrder)
			butler.GET("/orders/:id", handler.GetButlerOrderDetail)
			butler.POST("/nodes/:id/checkin", handler.NodeCheckin)
			butler.POST("/photos/upload", handler.UploadPhoto)
			butler.DELETE("/photos/:id", handler.DeletePhoto)
			butler.PUT("/photos/remark", handler.EditPhotoRemark)
			butler.POST("/report", handler.ReportIssue)
			butler.GET("/settlements", handler.ListButlerSettlements)
			butler.GET("/training", handler.ListTraining)
		}

		// Admin
		admin := v1.Group("/admin")
		{
			admin.POST("/login", handler.AdminLogin)
			admin.GET("/dashboard", handler.GetDashboard)
			admin.GET("/users", handler.ListAdminUsers)
			admin.GET("/users/:id", handler.GetAdminUserDetail)
			admin.POST("/member-cards", handler.AdminMemberCardOps)
			admin.GET("/orders", handler.ListAdminOrders)
			admin.PUT("/orders/:id/status", handler.UpdateOrderStatus)
			admin.GET("/butlers", handler.ListAdminButlers)
			admin.POST("/butlers", handler.CreateAdminButler)
			admin.PUT("/butlers/:id/status", handler.UpdateButlerStatus)
			admin.POST("/assign", handler.AdminAssignOrder)
			admin.GET("/reviews", handler.ListAdminReviews)
			admin.PUT("/reviews/:id/appeal", handler.ProcessAppeal)
			admin.GET("/photos", handler.ListAdminPhotos)
			admin.DELETE("/photos", handler.BatchDeletePhotos)
			admin.GET("/activities", handler.ListAdminActivities)
			admin.POST("/activities", handler.CreateAdminActivity)
			admin.PUT("/activities/:id", handler.UpdateAdminActivity)
			admin.DELETE("/activities/:id", handler.DeleteAdminActivity)
			admin.GET("/settlements", handler.ListAdminSettlements)
			admin.POST("/notifications/push", handler.PushNotification)
			admin.GET("/stats", handler.GetAdminStats)
		}
	}
}
