package template

import (
	"errors"

	"voting-system_zzl/core/config"
)

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Create(userID int64, req *CreateTemplateRequest) (*PollTemplate, error) {
	if req.Name == "" {
		return nil, errors.New("模板名称不能为空")
	}
	if req.Content == "" {
		return nil, errors.New("模板内容不能为空")
	}
	t := &PollTemplate{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Content:     req.Content,
		IsPublic:    req.IsPublic,
	}
	if t.IsPublic == 0 {
		t.IsPublic = 1
	}
	id, err := svc.store.Create(t)
	if err != nil {
		return nil, err
	}
	return svc.store.GetByID(id)
}

func (svc *Service) GetByID(id int64) (*PollTemplate, error) {
	t, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("模板不存在")
	}
	return t, nil
}

func (svc *Service) UseTemplate(id int64) (*PollTemplate, error) {
	t, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("模板不存在")
	}
	svc.store.IncrementUse(id)
	return t, nil
}

func (svc *Service) List(category string, page, pageSize int) ([]*PollTemplate, int64, error) {
	return svc.store.List(category, page, pageSize)
}

func (svc *Service) GetMyTemplates(userID int64, page, pageSize int) ([]*PollTemplate, int64, error) {
	return svc.store.GetMyTemplates(userID, page, pageSize)
}

func (svc *Service) Update(id, userID int64, req *CreateTemplateRequest) (*PollTemplate, error) {
	t, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("模板不存在")
	}
	if t.UserID != userID {
		return nil, errors.New("无权修改")
	}
	t.Name = req.Name
	t.Description = req.Description
	t.Category = req.Category
	t.Content = req.Content
	t.IsPublic = req.IsPublic
	if err := svc.store.Update(id, t); err != nil {
		return nil, err
	}
	return svc.store.GetByID(id)
}

func (svc *Service) Delete(id, userID int64, role string) error {
	t, err := svc.store.GetByID(id)
	if err != nil {
		return err
	}
	if t == nil {
		return errors.New("模板不存在")
	}
	if t.UserID != userID && role != "admin" {
		return errors.New("无权删除")
	}
	return svc.store.Delete(id)
}

func (svc *Service) GetCategories() ([]string, error) {
	return svc.store.GetCategories()
}
