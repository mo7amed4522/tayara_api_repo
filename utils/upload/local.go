package upload

import (
	"errors"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/utils"
	"go.uber.org/zap"
)

var mu sync.Mutex

// maxUploadSize caps a single uploaded file (10 MB) to prevent disk-exhaustion DoS.
const maxUploadSize int64 = 10 << 20

var allowedUploadExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	".pdf": true, ".doc": true, ".docx": true,
}

func isAllowedUploadExt(ext string) bool { return allowedUploadExts[ext] }

type Local struct{}

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@object: *Local
//@function: UploadFile
//@description: Upload File
//@param: file *multipart.FileHeader
//@return: string, string, error

func (*Local) UploadFile(file *multipart.FileHeader) (string, string, error) {
	return new(Local).UploadFileWithPath(file, "")
}

func (*Local) UploadFileWithPath(file *multipart.FileHeader, customPath string) (string, string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !isAllowedUploadExt(ext) {
		return "", "", errors.New("file type not allowed")
	}
	if file.Size <= 0 || file.Size > maxUploadSize {
		return "", "", errors.New("file size exceeds allowed limit")
	}
	if customPath != "" {
		clean := filepath.Clean(customPath)
		if clean == "." || strings.HasPrefix(clean, "..") || strings.ContainsAny(customPath, "/\\") {
			return "", "", errors.New("invalid upload path")
		}
	}
	name := strings.TrimSuffix(file.Filename, ext)
	name = utils.MD5V([]byte(name))
	filename := name + "_" + time.Now().Format("20060102150405") + ext
	var storePath, urlPath string
	if customPath != "" {
		storePath = global.GVA_CONFIG.Local.StorePath + "/" + customPath
		urlPath = global.GVA_CONFIG.Local.Path + "/" + customPath
	} else {
		storePath = global.GVA_CONFIG.Local.StorePath
		urlPath = global.GVA_CONFIG.Local.Path
	}
	mkdirErr := os.MkdirAll(storePath, os.ModePerm)
	if mkdirErr != nil {
		global.GVA_LOG.Error("function os.MkdirAll() failed", zap.Any("err", mkdirErr.Error()))
		return "", "", errors.New("function os.MkdirAll() failed, err:" + mkdirErr.Error())
	}
	p := storePath + "/" + filename
	filepath := urlPath + "/" + filename

	f, openError := file.Open() // Reading files
	if openError != nil {
		global.GVA_LOG.Error("function file.Open() failed", zap.Any("err", openError.Error()))
		return "", "", errors.New("function file.Open() failed, err:" + openError.Error())
	}
	defer f.Close() // Create file defer Close
	out, createErr := os.Create(p)
	if createErr != nil {
		global.GVA_LOG.Error("function os.Create() failed", zap.Any("err", createErr.Error()))

		return "", "", errors.New("function os.Create() failed, err:" + createErr.Error())
	}
	defer out.Close()             // Create file defer Close
	_, copyErr := io.Copy(out, f) // Transfer (copy) files
	if copyErr != nil {
		global.GVA_LOG.Error("function io.Copy() failed", zap.Any("err", copyErr.Error()))
		return "", "", errors.New("function io.Copy() failed, err:" + copyErr.Error())
	}
	return localPublicURL(filepath), filename, nil
}

func localPublicURL(path string) string {
	baseURL := strings.TrimRight(global.GVA_CONFIG.Local.BaseURL, "/")
	if envBase := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/"); envBase != "" {
		baseURL = envBase
	}
	if baseURL == "" {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return baseURL + path
}

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@object: *Local
//@function: DeleteFile
//@description: Delete file
//@param: key string
//@return: error

func (*Local) DeleteFile(key string) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	if strings.Contains(key, "..") || strings.ContainsAny(key, `\/:*?"<>|`) {
		return errors.New("invalid key")
	}
	p := filepath.Join(global.GVA_CONFIG.Local.StorePath, key)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return errors.New("The file does not exist.")
	}
	mu.Lock()
	defer mu.Unlock()

	err := os.Remove(p)
	if err != nil {
		return errors.New("File deletion failed.: " + err.Error())
	}

	return nil
}
