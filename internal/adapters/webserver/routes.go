package webserver

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Routes struct {
	*Server
}

func (s *Server) NewRoutes() *Routes {
	return &Routes{s}
}

func (r *Routes) Handler() http.Handler {
	g := gin.New()

	g.Use(cors.Default())
	g.Use(gzip.Gzip(gzip.DefaultCompression))
	// g.Use(r.middlewareWhitelistIP())

	g.GET("/metrics", func(ctx *gin.Context) {
		promhttp.HandlerFor(prometheus.DefaultGatherer, promhttp.HandlerOpts{
			DisableCompression: true,
		}).ServeHTTP(ctx.Writer, ctx.Request)
	})

	v1 := g.Group("/v1")

	v1.GET("/rsi/:side", r.getRsiHandler)
	v1.GET("/ma3/:side", r.getMa3Handler)

	return g
}

func (r *Routes) getRsiHandler(c *gin.Context) {
	side := strings.ToLower(c.Param("side"))

	go r.service.Rsi(side)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"time":    time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (r *Routes) getMa3Handler(c *gin.Context) {
	side := strings.ToLower(c.Param("side"))

	go r.service.Ma3(side)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"time":    time.Now().Format("2006-01-02 15:04:05"),
	})
}
