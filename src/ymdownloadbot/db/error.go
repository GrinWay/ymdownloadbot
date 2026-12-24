package db

import "errors"

var PoolCreationErr = errors.New("database pool creation failed")
var PoolPingErr = errors.New("database ping failed")
