package geoapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/epicsagas/korean-geocode/pkg/domain"
	"github.com/epicsagas/korean-geocode/pkg/router"
	"github.com/gin-gonic/gin"
)

const maxQueryRunes = 500

// RegisterRoutes는 Gin 라우터에 geocoding 엔드포인트를 등록합니다
// 기본 경로는 /v1/geocode와 /health입니다
func (api *GeoAPI) RegisterRoutes(r *gin.Engine) {
	api.RegisterRoutesWithPrefix(r, "")
}

// RegisterRoutesWithPrefix는 지정된 prefix와 함께 Gin 라우터에 엔드포인트를 등록합니다
// 예: prefix가 "/api"인 경우, 엔드포인트는 /api/v1/geocode가 됩니다
func (api *GeoAPI) RegisterRoutesWithPrefix(r *gin.Engine, prefix string) {
	v1 := r.Group(prefix + "/v1")
	{
		v1.GET("/geocode", api.geocodeHandler())
	}

	r.GET(prefix+"/health", api.healthHandler())
}

// geocodeHandler는 주소를 좌표로 변환하는 Gin 핸들러입니다
func (api *GeoAPI) geocodeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := strings.TrimSpace(c.Query("q"))
		if query == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "MISSING_PARAMETER",
					"message": "Missing required parameter",
					"details": "Query parameter 'q' is required",
				},
			})
			return
		}
		if utf8.RuneCountInString(query) > maxQueryRunes {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "INVALID_ADDRESS",
					"message": "Invalid address format",
					"details": "Query parameter 'q' exceeds maximum length",
				},
			})
			return
		}

		result, err := api.Router.Geocode(c.Request.Context(), query)
		if err != nil {
			api.handleGinError(c, err, query)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    result.Data,
			"meta": gin.H{
				"fallback_history": result.FallbackHistory,
				"query":            query,
			},
		})
	}
}

// healthHandler는 서버 및 Provider 상태를 확인하는 Gin 핸들러입니다
func (api *GeoAPI) healthHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		status := api.Router.GetProviderStatus()
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"status":    "healthy",
				"providers": status,
			},
		})
	}
}

// handleGinError는 Gin 컨텍스트에서 에러를 처리합니다
func (api *GeoAPI) handleGinError(c *gin.Context, err error, query string) {
	safeQuery := strings.NewReplacer("\r", " ", "\n", " ").Replace(query)
	log.Printf("❌ Geocode error for query '%s': %v", safeQuery, err)

	code := "GEOCODING_FAILED"
	message := "Failed to geocode address"
	details := "Failed to geocode the provided address"
	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, domain.ErrInvalidAddress):
		code = "INVALID_ADDRESS"
		message = "Invalid address format"
		details = "The provided address format is invalid"
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrProviderTimeout):
		code = "PROVIDER_TIMEOUT"
		message = "Provider request timeout"
		details = "Upstream geocoding provider timed out"
		status = http.StatusGatewayTimeout
	case errors.Is(err, domain.ErrProviderUnavailable):
		code = "PROVIDER_UNAVAILABLE"
		message = "Provider service unavailable"
		details = "Upstream geocoding provider is temporarily unavailable"
		status = http.StatusServiceUnavailable
	case errors.Is(err, domain.ErrQuotaExceeded):
		code = "QUOTA_EXCEEDED"
		message = "Provider quota exceeded"
		details = "Geocoding provider quota exceeded"
		status = http.StatusTooManyRequests
	case errors.Is(err, domain.ErrNoResultsFound):
		code = "NO_RESULTS"
		message = "No results found for the given address"
		details = "No geocoding results found"
		status = http.StatusNotFound
	}

	c.JSON(status, gin.H{
		"success": false,
		"error": gin.H{
			"code":    code,
			"message": message,
			"details": details,
		},
	})
}

// GeocodeResponse는 geocoding 응답 구조체입니다 (하위 호환성)
type GeocodeResponse struct {
	Data            interface{} `json:"data"`
	FallbackHistory []string    `json:"meta"`
}

// Geocode는 직접 geocoding을 수행하는 헬퍼 함수입니다 (Gin 없이 사용 가능)
func (api *GeoAPI) Geocode(query string) (*router.GeoRouteResult, error) {
	return api.Router.Geocode(context.Background(), query)
}
