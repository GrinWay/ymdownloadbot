package asset

type StatusType string

const (
	AssetStatusBotQueued                 StatusType = "bot-queued"
	AssetStatusBotDownloading            StatusType = "bot-downloading"
	AssetStatusBotDownloadError          StatusType = "bot-download-error"
	AssetStatusBotDownloaded             StatusType = "bot-downloaded"
	AssetStatusInternalProcessing        StatusType = "internal-processing"
	AssetStatusReadyForClientDownloading StatusType = "ready-for-client-downloading"
	AssetStatusClientDownloading         StatusType = "client-downloading"
	AssetStatusClientDownloadError       StatusType = "client-download-error"
	AssetStatusClientDownloaded          StatusType = "client-downloaded"
	AssetStatusUserDeleted               StatusType = "user-deleted"
)
