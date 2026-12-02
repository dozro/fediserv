// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package federation

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	ginlimiter "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

func rateLimit(limit int64) gin.HandlerFunc {
	rate := limiter.Rate{
		Period: time.Minute,
		Limit:  limit,
	}

	store := memory.NewStore()

	instance := limiter.New(store, rate)
	return ginlimiter.NewMiddleware(instance, ginlimiter.WithKeyGetter(func(c *gin.Context) string {
		return c.ClientIP()
	}), ginlimiter.WithErrorHandler(func(c *gin.Context, err error) {
		c.Header("Retry-After", "60")
		c.AbortWithStatusJSON(429, gin.H{
			"error":       "A rate limit has been exceeded.",
			"retry_after": 60,
		})
	}))
}
