// Package migrations ฝังไฟล์ SQL ลงใน binary เพื่อให้ `app migrate up` ทำงานได้โดยไม่ต้องพก .sql ไปด้วย
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
