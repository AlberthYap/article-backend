package posts

import (
	"database/sql"
	"net/http"
	"strconv"

	"article-service/internal/shared"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/article/", h.create)

	r.GET("/article", h.list)

	r.GET("/article/:id", h.getByID)

	r.PUT("/article/:id", h.update)
	r.PATCH("/article/:id", h.update)
	r.POST("/article/:id", h.update)

	r.DELETE("/article/:id", h.delete)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.BadRequest(c, err.Error())
		return
	}

	id, err := h.svc.Create(req)
	if err != nil {
		shared.Internal(c)
		return
	}

	shared.Success(c, http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) list(c *gin.Context) {
	limit, err1 := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, err2 := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err1 != nil || err2 != nil || limit <= 0 || offset < 0 {
		shared.BadRequest(c, "limit/offset must be valid numbers")
		return
	}

	out, err := h.svc.List(limit, offset)
	if err != nil {
		shared.Internal(c)
		return
	}

	shared.Success(c, http.StatusOK, out)
}

func (h *Handler) getByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		shared.BadRequest(c, "id must be valid number")
		return
	}

	p, err := h.svc.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			shared.NotFound(c, "article not found")
			return
		}
		shared.Internal(c)
		return
	}

	shared.Success(c, http.StatusOK, p)
}

func (h *Handler) update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		shared.BadRequest(c, "id must be valid number")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.BadRequest(c, err.Error())
		return
	}

	aff, err := h.svc.Update(id, req)
	if err != nil {
		shared.Internal(c)
		return
	}
	if aff == 0 {
		shared.NotFound(c, "article not found")
		return
	}

	shared.Success(c, http.StatusOK, gin.H{})
}

func (h *Handler) delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		shared.BadRequest(c, "id must be valid number")
		return
	}

	aff, err := h.svc.Delete(id)
	if err != nil {
		shared.Internal(c)
		return
	}
	if aff == 0 {
		shared.NotFound(c, "article not found")
		return
	}

	shared.Success(c, http.StatusOK, gin.H{})
}
