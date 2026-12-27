package tool

import (
	"context"
	"encoding/json"
	"errors"
	"ymdownloadbot/contextaware"
	"ymdownloadbot/repo"
)

type DeleteCurrentUser struct {
	repo *repo.Repository
}

func NewDeleteCurrentUser(repo *repo.Repository) *DeleteCurrentUser {
	return &DeleteCurrentUser{
		repo: repo,
	}
}

func DIProvide(repo *repo.Repository) *DeleteCurrentUser {
	return NewDeleteCurrentUser(repo)
}

func (d *DeleteCurrentUser) Name() string {
	return "DeleteCurrentUser"
}

func (d *DeleteCurrentUser) Description() string {
	return "Delete current user, it will delete user_llm_token of current user as well." +
		"Use it if you want to remove data of the current user completely." +
		"Client may ask can I remove my account or all my info from here." +
		"Client may ask completely stop working here and remove all the data about him." +
		"This method exactly removes the data about client from the system."
}

func (d *DeleteCurrentUser) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
		"required":   []string{},
	}
}

func (d *DeleteCurrentUser) Exec(ctx context.Context, args json.RawMessage) (string, error) {
	currentVkUserId, ok := contextaware.GetVkUserId(ctx)
	if !ok {
		return "", errors.New("user id not found, unable to delete")
	}

	deleted, err := d.repo.DeleteUserByVkUserId(ctx, currentVkUserId)
	if err != nil {
		return "", err
	}

	if deleted {
		return "current user deleted successfully", nil
	}

	return "user not deleted", nil
}
