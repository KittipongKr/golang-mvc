package configs

var (
	HeaderAuthorization = "Authorization"
	BearerToken         = "Bearer "

	UserLocal = "user_local"
)

// ชื่อ bucket (ตรงกับที่ minio-init สร้างใน docker-compose.yml)
const (
	BucketVideoRaw    = "video-raw"
	BucketVideoHLS    = "video-hls"
	BucketAttachments = "attachments"
	BucketPublic      = "public"
)
