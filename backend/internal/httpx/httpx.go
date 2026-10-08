// Package httpx contains the standard JSON responses, errors, pagination and
// validation helpers shared by all handlers (docs/SPEC.md §3).
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Error codes (SPEC §3).
const (
	CodeValidation    = "validation_error" // 422
	CodeUnauthorized  = "unauthorized"     // 401
	CodeForbidden     = "forbidden"        // 403
	CodeNotFound      = "not_found"        // 404
	CodeConflict      = "conflict"         // 409
	CodeCaptchaFailed = "captcha_failed"   // 400
	CodeBadRequest    = "bad_request"      // 400
	CodeRateLimited   = "rate_limited"     // 429
	CodeInternal      = "internal"         // 500
)

// Pagination defaults.
const (
	DefaultPerPage = 20
	MaxPerPage     = 100
)

func init() {
	// Report validation errors using the JSON field names.
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			for _, tag := range []string{"json", "form"} {
				name := strings.SplitN(f.Tag.Get(tag), ",", 2)[0]
				if name == "-" {
					return ""
				}
				if name != "" {
					return name
				}
			}
			return f.Name
		})
	}
}

// OK writes data as JSON with the given status.
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, data)
}

// Error writes {"error":{"code","message"}} and aborts the chain.
func Error(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

// ValidationError writes a 422 validation_error with per-field messages. The
// top-level message is the first field message (alphabetical by field).
func ValidationError(c *gin.Context, fields map[string]string) {
	msg := "Datele trimise nu sunt valide"
	if len(fields) > 0 {
		keys := make([]string, 0, len(fields))
		for k := range fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		msg = fields[keys[0]]
	}
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
		"code": CodeValidation, "message": msg, "fields": fields,
	}})
}

// Shortcuts for the common errors.
func BadRequest(c *gin.Context, msg string) { Error(c, http.StatusBadRequest, CodeBadRequest, msg) }

// Unauthorized writes 401.
func Unauthorized(c *gin.Context, msg string) {
	if msg == "" {
		msg = "Autentificare necesară"
	}
	Error(c, http.StatusUnauthorized, CodeUnauthorized, msg)
}

// Forbidden writes 403.
func Forbidden(c *gin.Context, msg string) {
	if msg == "" {
		msg = "Nu ai permisiunea pentru această acțiune"
	}
	Error(c, http.StatusForbidden, CodeForbidden, msg)
}

// NotFound writes 404.
func NotFound(c *gin.Context, msg string) {
	if msg == "" {
		msg = "Resursa nu a fost găsită"
	}
	Error(c, http.StatusNotFound, CodeNotFound, msg)
}

// Conflict writes 409.
func Conflict(c *gin.Context, msg string) { Error(c, http.StatusConflict, CodeConflict, msg) }

// CaptchaFailed writes 400 captcha_failed.
func CaptchaFailed(c *gin.Context) {
	Error(c, http.StatusBadRequest, CodeCaptchaFailed, "Verificarea captcha a eșuat. Încearcă din nou.")
}

// Internal logs err and writes 500 internal.
func Internal(c *gin.Context, err error) {
	if err != nil {
		log.Printf("internal error on %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	}
	Error(c, http.StatusInternalServerError, CodeInternal, "A apărut o eroare internă")
}

// Paginate reads ?page= (default 1) and ?per_page= (default 20, max 100).
func Paginate(c *gin.Context) (page, perPage int) {
	page, _ = strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ = strconv.Atoi(c.Query("per_page"))
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}
	return page, perPage
}

// Offset returns the SQL offset for page/perPage.
func Offset(page, perPage int) int { return (page - 1) * perPage }

// Paged builds {"items","total","page","per_page"}. A nil slice is rendered as [].
func Paged(items any, total int64, page, perPage int) gin.H {
	return gin.H{"items": NonNil(items), "total": total, "page": page, "per_page": perPage}
}

// NonNil returns an empty slice for a nil slice/nil value, so JSON shows [].
func NonNil(items any) any {
	if items == nil {
		return []any{}
	}
	v := reflect.ValueOf(items)
	if v.Kind() == reflect.Slice && v.IsNil() {
		return reflect.MakeSlice(v.Type(), 0, 0).Interface()
	}
	return items
}

// ParseID parses the uint path parameter `name`. On failure it writes 404
// not_found and returns false.
func ParseID(c *gin.Context, name string) (uint, bool) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || n == 0 {
		NotFound(c, "")
		return 0, false
	}
	return uint(n), true
}

// BindJSON binds the JSON body into dst and validates `binding:"..."` tags.
// On error it writes 422 validation_error (with fields) and returns false.
func BindJSON(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		fields := map[string]string{}
		for _, fe := range verrs {
			name := fe.Field()
			if _, exists := fields[name]; !exists {
				fields[name] = fieldMessage(fe)
			}
		}
		ValidationError(c, fields)
		return false
	}
	var ute *json.UnmarshalTypeError
	if errors.As(err, &ute) && ute.Field != "" {
		ValidationError(c, map[string]string{ute.Field: "Tip de date invalid"})
		return false
	}
	if errors.Is(err, io.EOF) {
		ValidationError(c, map[string]string{"body": "Corpul cererii lipsește"})
		return false
	}
	ValidationError(c, map[string]string{"body": "JSON invalid"})
	return false
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Câmp obligatoriu"
	case "email":
		return "Adresă de email invalidă"
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Minim %s caractere", fe.Param())
		}
		return fmt.Sprintf("Valoarea minimă este %s", fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Maxim %s caractere", fe.Param())
		}
		return fmt.Sprintf("Valoarea maximă este %s", fe.Param())
	case "gte":
		return fmt.Sprintf("Valoarea trebuie să fie cel puțin %s", fe.Param())
	case "lte":
		return fmt.Sprintf("Valoarea trebuie să fie cel mult %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("Valoare invalidă (permis: %s)", fe.Param())
	default:
		return "Valoare invalidă"
	}
}
