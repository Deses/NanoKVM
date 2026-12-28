package download

import (
	"NanoKVM-Server/proto"
	"fmt"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type Service struct{ failed atomic.Bool }

var sentinelPath = "/tmp/.download_in_progress"

func NewService() *Service {
	// Clear sentinel
	// If we are starting from scratch, we need to remove the sentinel file as any downloads at this point are done or broken
	_ = os.Remove(sentinelPath)
	return &Service{}
}

func (s *Service) ImageEnabled(c *gin.Context) {
	var rsp proto.Response

	file, err := os.CreateTemp("/data", ".probe-*")
	if err == nil {
		file.Close()
		os.Remove(file.Name())
	}
	rsp.OkRspWithData(c, &proto.ImageEnabledRsp{Enabled: err == nil})
}

func (s *Service) StatusImage(c *gin.Context) {
	var rsp proto.Response

	var file, percentage string
	status := "idle"
	if content, err := os.ReadFile(sentinelPath); err == nil {
		status = "in_progress"
		file, percentage, _ = strings.Cut(string(content), "\n")
	} else if s.failed.Load() {
		status = "failed"
	}
	rsp.OkRspWithData(c, &proto.StatusImageRsp{Status: status, File: file, Percentage: percentage})
}

func (s *Service) DownloadImage(c *gin.Context) {
	var req proto.MountImageReq
	var rsp proto.Response

	log.Debug("DownloadImage")

	if err := proto.ParseFormRequest(c, &req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}

	if req.File == "" {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}
	// Parse the URI to see if its valid http/s
	u, err := url.Parse(req.File)
	if err != nil || u.Scheme == "" || u.Host == "" {
		rsp.ErrRsp(c, -1, "invalid url")
		return
	}

	name := filepath.Base(u.Path)
	if (u.Scheme != "http" && u.Scheme != "https") || name == "." || name == ".." || name == "/" {
		rsp.ErrRsp(c, -1, "invalid url")
		return
	}
	marker, err := os.OpenFile(sentinelPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot start download or download in progress")
		return
	}
	s.failed.Store(false)
	_, err = marker.WriteString(req.File)
	closeErr := marker.Close()
	if err != nil || closeErr != nil {
		os.Remove(sentinelPath)
		rsp.ErrRsp(c, -1, "failed to initialize download")
		return
	}
	go s.download(req.File, filepath.Join("/data", name))
	rsp.OkRspWithData(c, &proto.StatusImageRsp{Status: "in_progress", File: req.File})
}

func (s *Service) download(source, destination string) {
	defer os.Remove(sentinelPath)
	if err := saveImage(source, destination); err != nil {
		s.failed.Store(true)
		log.Errorf("image download failed: %v", err)
	}
}

func saveImage(source, destination string) error {
	resp, err := http.Get(source)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	out, err := os.CreateTemp(filepath.Dir(destination), ".image-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	writer := &loggingWriter{writer: out, totalSize: resp.ContentLength, source: source}
	_, err = io.Copy(writer, resp.Body)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if writer.total == 0 {
		return fmt.Errorf("empty image")
	}
	return os.Rename(out.Name(), destination)
}

type loggingWriter struct {
	writer           io.Writer
	total, totalSize int64
	source           string
	next             time.Time
}

func (lw *loggingWriter) Write(p []byte) (int, error) {
	n, err := lw.writer.Write(p)
	lw.total += int64(n)
	if lw.totalSize > 0 && time.Now().After(lw.next) {
		lw.next = time.Now().Add(2500 * time.Millisecond)
		progress := fmt.Sprintf("%s\n%.2f%%", lw.source, 100*float64(lw.total)/float64(lw.totalSize))
		if e := os.WriteFile(sentinelPath, []byte(progress), 0600); e != nil {
			log.Warn(e)
		}
	}
	return n, err
}
