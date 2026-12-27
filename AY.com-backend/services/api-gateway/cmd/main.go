package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	_ "gitHub.com/Aldriczz/AY.com-backend/services/api-gateway/docs"
	"gitHub.com/Aldriczz/AY.com-backend/services/api-gateway/internal/handlers"
	"gitHub.com/Aldriczz/AY.com-backend/services/api-gateway/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// @title AY.com API Gateway
// @version 1.0
// @description Main API Gateway for AY.com backend services

// @contact.name API Support
// @contact.email support@ay.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token

func main() {
	godotenv.Load()

	environment := os.Getenv("ENVIRONMENT")
	isDevMode := environment == "development" || environment == ""

	logLevel := zapcore.InfoLevel
	if isDevMode {
		logLevel = zapcore.DebugLevel
	}

	logger := utils.New(isDevMode, logLevel)
	defer logger.Sync()

	logger.Info("Starting API Gateway",
		zap.String("environment", environment))

	r := gin.New()
	r.Use(middleware.RequestLogger(), gin.Recovery())
	r.Use(middleware.Metrics())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{handlers.AllowedOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "Accept", "Origin", "Sec-WebSocket-Protocol", "Sec-WebSocket-Version", "Sec-WebSocket-Extensions", "Sec-WebSocket-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 60 * 60,
	}))

	logger.Info("Establishing connections to microservices")	
	userClient, userClientClose := handlers.NewUserServiceClient(utils.EnvOr("USER_SERVICE_ADDR", "user-service:50051"))
	authClient, authClientClose := handlers.NewAuthServiceClient(utils.EnvOr("AUTH_SERVICE_ADDR", "auth-service:50052"))
	threadClient, threadClientClose := handlers.NewThreadServiceClient(utils.EnvOr("THREAD_SERVICE_ADDR", "thread-service:50053"))
	notificationClient, notificationClientClose := handlers.NewNotificationServiceClient(utils.EnvOr("NOTIFICATION_SERVICE_ADDR", "notification-service:50055"))
	messageClient, messageClientClose := handlers.NewMessageServiceClient(utils.EnvOr("MESSAGE_SERVICE_ADDR", "message-service:50056"))
	communityClient, communityClientClose := handlers.NewCommunityServiceClient(utils.EnvOr("COMMUNITY_SERVICE_ADDR", "community-service:50057"))

	defer userClientClose()
	defer authClientClose()
	defer threadClientClose()
	defer messageClientClose()
	defer notificationClientClose()
	defer communityClientClose()

	logger.Debug("Setting up middleware")
	authMiddleware := middleware.NewAuthMiddleware(authClient)
	admin := middleware.RequireAdmin()
	self := middleware.RequireSelf("id")
	moderator := middleware.RequireCommunityModerator(communityClient)

	if environment != "production" {
		logger.Info("Enabling Swagger documentation endpoint")
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	logger.Debug("Registering API routes")
	api := r.Group("/api/v1")
	api.GET("/ping", handlers.Ping)

	limiter := handlers.NewRateLimiter(utils.EnvOr("REDIS_ADDR", "redis-service:6379"), logger)
	authHandler := handlers.NewAuthHandler(authClient, logger, limiter)
	api.POST("/auth/register", handlers.NewUserHandler(userClient, logger).CreateUser)	
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/google", authHandler.GoogleLogin)
	api.GET("/auth/verifyToken", authHandler.ValidateToken)
	api.POST("/auth/send-verification-code", authHandler.SendVerificationCode)
	api.POST("/auth/validate-verification-code", authHandler.ValidateVerificationCode)
	
	forgotPasswordHandler := handlers.NewForgotPasswordHandler(userClient, logger, limiter)
	api.POST("/auth/forgot-password/get-question", forgotPasswordHandler.GetSecurityQuestion)
	api.POST("/auth/forgot-password/validate-answer", forgotPasswordHandler.ValidateSecurityAnswer)
	api.POST("/auth/forgot-password/reset-password", forgotPasswordHandler.ResetPassword)

	logger.Debug("Setting up WebSocket handler")
	spamDetectionURL := utils.EnvOr("SPAM_DETECTION_URL", "http://spam-detection-api:8000")
	websocketHandler := handlers.NewWebSocketHandler(messageClient, userClient, spamDetectionURL, logger)
	websocketHandler.SetAuthClient(authClient)

	api.GET("/ws", websocketHandler.HandleWebSocket)

	protected := api.Group("/")
	protected.Use(authMiddleware.Authenticate())
	{
		websocket := protected.Group("/ws")
		{		websocket.GET("/status", websocketHandler.GetStatus)
		}

		userHandler := handlers.NewUserHandler(userClient, logger)
		users := protected.Group("/user")
		{
			users.GET("/getCurrentUser", userHandler.GetCurrentUser)
			users.GET("/topUsers", userHandler.GetTopThreeUsersByFollowers)
			users.GET("", userHandler.GetAllUsers)
			users.GET("/:id", userHandler.GetUserById)
			users.POST("", userHandler.CreateUser)
			users.PUT("/:id", self, userHandler.UpdateUser)
			users.GET("/paginated", userHandler.GetPaginatedUsers)

			users.POST("/follow", userHandler.FollowUser)			
			users.POST("/block", userHandler.BlockUser)
			users.POST("/unblock", userHandler.UnblockUser)
			users.POST("/report", userHandler.ReportUser)
			users.POST("/ban", admin, userHandler.BanUser)
			users.POST("/unban", admin, userHandler.UnbanUser)
			users.GET("/blocked/:userId", middleware.RequireSelf("userId"), userHandler.GetBlockedUsers)
			users.GET("/reported", admin, userHandler.GetReportedUsers)
			users.POST("/report/accept", admin, userHandler.AcceptReportedUser)
			users.POST("/report/reject", admin, userHandler.RejectReportedUser)
			
			users.GET("/premium/requests", admin, userHandler.GetAllPremiumRequests)
			users.POST("/premium/request", userHandler.CreatePremiumrequest)
			users.POST("/premium/accept", admin, userHandler.AcceptPremiumRequest)
			users.POST("/premium/reject", admin, userHandler.RejectPremiumRequest)
			
			users.GET("/:id/preferences", userHandler.GetUserPreferences)
			users.PUT("/:id/preferences", self, userHandler.UpdateUserPreferences)
		}

		threadHandler := handlers.NewThreadHandler(threadClient, logger)
		threads := protected.Group("/thread")
		{
			threads.GET("", threadHandler.GetAllThreads)
			threads.GET("/likedThreads/:id", threadHandler.GetUserLikedThreads)
			threads.GET("/paginated", threadHandler.GetPaginatedThreads)
			threads.GET("/following", threadHandler.GetFollowingThreads)
			threads.GET("/community/:id", threadHandler.GetThreadsByCommunityId)
			threads.GET("/:id", threadHandler.GetThreadById)
			threads.GET("/allReplies/:id", threadHandler.GetAllThreadsReplies)
			threads.POST("", threadHandler.CreateThread)
			threads.POST("/like", threadHandler.LikeThread)
			threads.POST("/retweet", threadHandler.RetweetThread)
			threads.POST("/bookmark", threadHandler.BookmarkThread)

			threads.DELETE("/:id", threadHandler.DeleteThread)

			threads.GET("/usId/:id", threadHandler.GetThreadsByUserId)
			threads.GET("/parent/:id", threadHandler.GetThreadsReplies)
			threads.GET("/bookmark/:id", self, threadHandler.GetBookmarkThreads)
			threads.POST("/pinThread", threadHandler.PinThread)
		}

		messageHandler := handlers.NewMessageHandler(messageClient, handlers.NewSpamDetectionClient(spamDetectionURL, logger))
		messages := protected.Group("/message")
		{
			messages.GET("/conversations", messageHandler.GetConversations)
			messages.GET("/conversation/:id", messageHandler.GetConversationById)
			messages.GET("/conversation/:id/messages", messageHandler.GetMessages)
			messages.POST("/conversation", messageHandler.CreateConversation)
			messages.POST("/conversation/participant/add", messageHandler.AddParticipantToConversation)
			messages.POST("/conversation/participant/remove", messageHandler.RemoveParticipantFromConversation)
			messages.POST("/send", messageHandler.SendMessage)
			messages.POST("/unsend", messageHandler.UnsendMessage)
			messages.DELETE("/conversation/:id", messageHandler.DeleteConversation)
		}

		categoryHandler := handlers.NewThreadCategoryHandler(threadClient, logger)
		categories := protected.Group("/categories")
		{
			categories.GET("", categoryHandler.GetAllCategories)
			categories.POST("", admin, categoryHandler.CreateCategory)
			categories.DELETE("/:id", admin, categoryHandler.DeleteCategory)
			categories.PUT("/:id", admin, categoryHandler.UpdateCategory)
		}

		notificationHandler := handlers.NewNotificationHandler(notificationClient)
		notification := protected.Group("/notification")
		{
			notification.GET("/:userId", middleware.RequireSelf("userId"), notificationHandler.GetNotificationsByRecipientId)
		}

		communityHandler := handlers.NewCommunityHandler(communityClient, logger)
		communities := protected.Group("/community")
		{
			communities.GET("", communityHandler.GetAllCommunities)
			communities.GET("/pendingCommunity", admin, communityHandler.GetAllPendingCommunities)
			communities.POST("", communityHandler.CreateCommunity)
			communities.GET("/:id", communityHandler.GetCommunity)
			communities.GET("/:id/members/count", communityHandler.GetCommunityMemberCount)
			communities.GET("/:id/top-members", communityHandler.GetTopCommunityMembers)

			communities.GET("/:id/members", communityHandler.GetAllCommunityMembers)
			communities.GET("/:id/members/byRole", communityHandler.GetCommunityMembersByRole)
			communities.POST("/:id/members/byRole", admin, communityHandler.UpdateMemberRole)
			communities.POST("/:id/leave", communityHandler.LeaveCommunity)
			communities.GET("/:id/membership", communityHandler.CheckMembershipStatus)
			communities.POST("/:id/members/promote", moderator, communityHandler.PromoteToModerator)
			communities.POST("/:id/moderators/demote", moderator, communityHandler.DemoteFromModerator)

			communities.POST("/:id/join", communityHandler.CreateJoinRequest)
			communities.GET("/:id/requests", moderator, communityHandler.GetAllJoinRequests)
			communities.POST("/requests/:request_id/approve", communityHandler.ApproveJoinRequest)
			communities.POST("/requests/:request_id/reject", communityHandler.RejectJoinRequest)

			communities.POST("/communityRequests/:community_id/approve", admin, communityHandler.ApproveCommunityRequest)
			communities.POST("/communityRequests/:community_id/reject", admin, communityHandler.RejectCommunityRequest)

			communities.GET("/joined", communityHandler.GetUserJoinedCommunities)
			communities.GET("/pendingUser", communityHandler.GetUserPendingRequests)
			communities.GET("/categories", communityHandler.GetAllCategories)
			communities.PUT("/category/:id", admin, communityHandler.UpdateCategory)
			communities.DELETE("/category/:id", admin, communityHandler.DeleteCategory)
			communities.POST("/category", admin, communityHandler.CreateCategory)
		}
	}

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		logger.Info("API Gateway started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start API Gateway", zap.Error(err))
		}
	}()

	// Separate port so metrics are never exposed through the public API port.
	go func() {
		if err := http.ListenAndServe(":9091", promhttp.Handler()); err != nil {
			logger.Error("Metrics server stopped", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down API Gateway...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("API Gateway shutdown failed", zap.Error(err))
	}
	logger.Info("API Gateway shutdown complete")
}