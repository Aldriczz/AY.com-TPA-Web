package middleware

import (
	"context"
	"net/http"
	"time"

	pb_community "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	"github.com/gin-gonic/gin"
)

func forbid(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "You do not have permission to perform this action"})
}

// RequireAdmin must run after Authenticate.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !c.GetBool("isAdmin") {
			forbid(c)
		}
	}
}

// RequireSelf only lets users reach the resource whose path param is their own id.
func RequireSelf(param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id := c.GetString("userId"); id == "" || c.Param(param) != id {
			forbid(c)
		}
	}
}

// RequireCommunityModerator checks the caller's role in the community named by the :id param.
func RequireCommunityModerator(client pb_community.CommunityServiceClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		resp, err := client.CheckMembershipStatus(ctx, &pb_community.CheckMembershipStatusRequest{
			CommunityId: c.Param("id"),
			UserId:      c.GetString("userId"),
		})
		if err != nil || (resp.Role != "owner" && resp.Role != "moderator") {
			forbid(c)
		}
	}
}
