package asset

type StatusType string

const (
	AssetStatusBotDownloading            StatusType = "bot-downloading"
	AssetStatusBotDownloaded             StatusType = "bot-downloaded"
	AssetStatusInternalProcessing        StatusType = "internal-processing"
	AssetStatusReadyForClientDownloading StatusType = "ready-for-client-downloading"
	AssetStatusClientDownloading         StatusType = "client-downloading"
	AssetStatusClientDownloadError       StatusType = "client-download-error"
	AssetStatusClientDownloaded          StatusType = "client-downloaded"
	AssetStatusUserDeleted               StatusType = "user-deleted"
)
