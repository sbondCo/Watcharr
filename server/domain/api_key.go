package domain

import "github.com/sbondCo/Watcharr/database/entity"

type ApiKeyCreateRequest struct {
	Name   string             `json:"name" binding:"required,max=100"`
	Scopes entity.ApiKeyScope `json:"scopes" binding:"required"`
}
