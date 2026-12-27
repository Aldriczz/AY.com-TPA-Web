package handlers

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// attemptLimit caps guesses per account and per client address within a fixed window.
type attemptLimit struct {
	action     string
	window     time.Duration
	perAccount int64
	perAddress int64
	// failClosed refuses attempts while Redis is unreachable instead of letting them through.
	failClosed bool
}

var (
	// Login stays available without Redis: passwords are slow-hashed, and an outage must not lock everyone out.
	loginLimit = attemptLimit{action: "login", window: 15 * time.Minute, perAccount: 10, perAddress: 50}
	// A security answer is easy to guess and hands over the account, so it is never accepted uncounted.
	answerLimit = attemptLimit{action: "security-answer", window: time.Hour, perAccount: 5, perAddress: 20, failClosed: true}
	// An emailed code has six digits and is stored in Redis too, so there is nothing to keep available without it.
	codeLimit = attemptLimit{action: "verification-code", window: 15 * time.Minute, perAccount: 5, perAddress: 20, failClosed: true}
)

type attemptCounter interface {
	// hit records an attempt before its outcome is known, so parallel guesses cannot slip through.
	hit(ctx context.Context, key string, window time.Duration) (count int64, resetIn time.Duration, err error)
	reset(ctx context.Context, key string) error
}

type RateLimiter struct {
	counter attemptCounter
	logger  utils.Logger
}

func NewRateLimiter(redisAddr string, logger utils.Logger) *RateLimiter {
	return &RateLimiter{counter: newRedisCounter(redisAddr), logger: logger}
}

// allow counts one attempt. When it returns false it has already written the response.
func (l *RateLimiter) allow(c *gin.Context, limit attemptLimit, account string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// The address goes first so that a blocked client cannot use up someone else's account limit.
	for _, check := range []struct {
		key string
		max int64
	}{
		{limit.key("address", clientNetwork(c)), limit.perAddress},
		{limit.key("account", account), limit.perAccount},
	} {
		count, resetIn, err := l.counter.hit(ctx, check.key, limit.window)
		if err != nil {
			l.logger.Error("Rate limit store unavailable", zap.String("action", limit.action), zap.Bool("refused", limit.failClosed), zap.Error(err))
			if limit.failClosed {
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, utils.ResponseFormat{
					Message: "This is temporarily unavailable. Please try again later.",
				})
			}
			return !limit.failClosed
		}
		if count > check.max {
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(resetIn.Seconds()))))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, utils.ResponseFormat{
				Message: fmt.Sprintf("Too many attempts. Try again in %d minutes.", int(math.Ceil(resetIn.Minutes()))),
			})
			return false
		}
	}
	return true
}

// succeeded forgets the account's failed attempts. The address keeps its count, or an attacker
// could reset it by signing in to an account of their own.
func (l *RateLimiter) succeeded(limit attemptLimit, account string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := l.counter.reset(ctx, limit.key("account", account)); err != nil {
		l.logger.Warn("Failed to clear rate limit", zap.String("action", limit.action), zap.Error(err))
	}
}

// key hashes the subject, which keeps emails out of Redis and bounds the key length.
func (limit attemptLimit) key(kind, subject string) string {
	return fmt.Sprintf("ratelimit:%s:%s:%x", limit.action, kind, sha256.Sum256([]byte(subject)))
}

// clientNetwork is the peer of the TCP connection. X-Forwarded-For is ignored because any client can set it.
// shortcut: behind a reverse proxy all clients share one address; read the header from that proxy only once there is one.
func clientNetwork(c *gin.Context) string {
	ip := c.RemoteIP()
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Unmap().Is4() {
		return ip
	}
	// One IPv6 customer usually controls a whole /64.
	network, _ := addr.WithZone("").Prefix(64)
	return network.String()
}

type redisCounter struct {
	client *redis.Client
}

func newRedisCounter(addr string) redisCounter {
	return redisCounter{redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  500 * time.Millisecond,
		ReadTimeout:  500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
	})}
}

func (r redisCounter) hit(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	var count *redis.IntCmd
	var ttl *redis.DurationCmd
	// One transaction, so that a counter can never exist without an expiry.
	_, err := r.client.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.SetNX(ctx, key, 0, window)
		count = p.Incr(ctx, key)
		ttl = p.PTTL(ctx, key)
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return count.Val(), ttl.Val(), nil
}

func (r redisCounter) reset(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}
