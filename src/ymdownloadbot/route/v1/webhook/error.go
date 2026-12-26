package webhook

import "errors"

var invalidVkSecretErr = errors.New("неправильный VK секрет")
var invalidVkGroupErr = errors.New("неправильная VK группа")
var missingEventIdErr = errors.New("упущен event_id, ошибка vk")
var dbErr = errors.New("ошибка базы данных")
