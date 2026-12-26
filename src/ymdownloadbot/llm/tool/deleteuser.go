package tool

import (
	"context"
	"encoding/json"
	"errors"
	"ymdownloadbot/contextaware"
	"ymdownloadbot/repo"
)

type DeleteCurrentUser struct{}

func (at DeleteCurrentUser) Name() string {
	return "DeleteCurrentUser"
}

func (at DeleteCurrentUser) Description() string {
	return "Delete current user, it will delete user_llm_token of current user as well." +
		"Use it if you want to remove data of the current user completely." +
		"Client may ask can I remove my account or all my info from here." +
		"Client may ask completely stop working here and remove all the data about him." +
		"This method exactly removes the data about client from the system."
}

func (at DeleteCurrentUser) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
		"required":   []string{},
	}
}

func (at DeleteCurrentUser) Exec(ctx context.Context, args json.RawMessage) (string, error) {
	currentVkUserId, ok := contextaware.GetVkUserId(ctx)
	if !ok {
		return "", errors.New("user id not found, unable to delete")
	}

	ok, err := repo.DeleteUserByVkUserId(ctx, currentVkUserId)
	if err != nil {
		return "", err
	}

	var msg string
	if ok {
		msg = "current user deleted successfully"
	} else {
		msg = "user not deleted"
	}

	return msg, nil
}
