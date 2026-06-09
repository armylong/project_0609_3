package tag

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Tag struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	UsageCount int       `json:"usage_count"`
	CreatedAt  time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) List() ([]*Tag, error) {
	rows, err := s.db.Query(`SELECT id, name, usage_count, created_at FROM tags ORDER BY usage_count DESC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []*Tag{}
	for rows.Next() {
		tag := &Tag{}
		err := rows.Scan(&tag.ID, &tag.Name, &tag.UsageCount, &tag.CreatedAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func (s *Store) GetByID(id int64) (*Tag, error) {
	tag := &Tag{}
	err := s.db.QueryRow(`SELECT id, name, usage_count, created_at FROM tags WHERE id=?`, id).Scan(&tag.ID, &tag.Name, &tag.UsageCount, &tag.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return tag, err
}

func (s *Store) Create(name string) (int64, error) {
	result, err := s.db.Exec(`INSERT INTO tags (name) VALUES (?)`, name)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) Update(id int64, name string) error {
	_, err := s.db.Exec(`UPDATE tags SET name=? WHERE id=?`, name, id)
	return err
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM tags WHERE id=?`, id)
	return err
}

func (s *Store) GetHotTags(limit int) ([]*Tag, error) {
	rows, err := s.db.Query(`SELECT id, name, usage_count, created_at FROM tags ORDER BY usage_count DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []*Tag{}
	for rows.Next() {
		tag := &Tag{}
		err := rows.Scan(&tag.ID, &tag.Name, &tag.UsageCount, &tag.CreatedAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) List(c *gin.Context) {
	tags, err := h.store.List()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, tags)
}

func (h *Handler) GetHotTags(c *gin.Context) {
	limit := server.GetQueryInt(c, "limit", 20)
	tags, err := h.store.GetHotTags(limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, tags)
}

func (h *Handler) Create(c *gin.Context) {
	var req struct {
		Name string `json:"name" validate:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	id, err := h.store.Create(req.Name)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, gin.H{"id": id})
}

func (h *Handler) Update(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	var req struct {
		Name string `json:"name" validate:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.store.Update(id, req.Name); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	if err := h.store.Delete(id); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	api.GET("/tags", handler.List)
	api.GET("/tags/hot", handler.GetHotTags)

	admin := api.Group("/admin/tags").Use(server.AuthMiddleware(cfg), server.AdminOnly())
	{
		admin.POST("", handler.Create)
		admin.PUT("/:id", handler.Update)
		admin.DELETE("/:id", handler.Delete)
	}
}
