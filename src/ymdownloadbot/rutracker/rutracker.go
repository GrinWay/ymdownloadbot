package rutracker

import "context"

func Login(ctx context.Context, username, password string) error {
	// todo current

	return nil
}

func Search(ctx context.Context, query, sort, order string) ([]any, error) {
	// todo current

	return nil, nil
}

func Download(ctx context.Context, torrentId string) (string, error) {
	var absPath string

	// todo current
	return absPath, nil
}
