package vm

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

const (
	SwapFile    = "/swapfile"
	InittabPath = "/etc/inittab"
	TempInittab = "/etc/.inittab.tmp"
)

func (s *Service) GetSwap(c *gin.Context) {
	var rsp proto.Response

	rsp.OkRspWithData(c, &proto.GetSwapRsp{
		Size: getSwapSize(),
	})
}

var swapMu sync.Mutex

func (s *Service) SetSwap(c *gin.Context) {
	var rsp proto.Response
	var req proto.SetSwapReq

	if err := proto.ParseFormRequest(c, &req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}

	swapMu.Lock()
	defer swapMu.Unlock()
	size := getSwapSize()
	if req.Size == size {
		if err := setInittab(size > 0); err != nil {
			rsp.ErrRsp(c, -3, "update inittab failed")
			return
		}
		rsp.OkRsp(c)
		return
	}

	if req.Size == 0 {
		if err := disableSwap(); err != nil {
			rsp.ErrRsp(c, -2, "disable swap failed")
			return
		}
		if err := setInittab(false); err != nil {
			rsp.ErrRsp(c, -3, "disable inittab failed")
			return
		}
	} else {
		if err := enableSwap(req.Size); err != nil {
			rsp.ErrRsp(c, -4, "enable swap failed")
			return
		}
		if err := setInittab(true); err != nil {
			rsp.ErrRsp(c, -5, "enable inittab failed")
			return
		}
	}

	rsp.OkRsp(c)
}

func getSwapSize() int64 {
	fileInfo, err := os.Stat(SwapFile)
	if err != nil {
		return 0
	}

	return fileInfo.Size() / 1024 / 1024
}

func enableSwap(size int64) error {
	if getSwapSize() > 0 {
		if err := disableSwap(); err != nil {
			return err
		}
	}

	commands := []string{
		fmt.Sprintf("fallocate -l %dM %s", size, SwapFile),
		fmt.Sprintf("chmod 600 %s", SwapFile),
		fmt.Sprintf("mkswap %s", SwapFile),
		fmt.Sprintf("swapon %s", SwapFile),
	}

	for _, command := range commands {
		err := exec.Command("sh", "-c", command).Run()
		if err != nil {
			log.Errorf("failed to execute %s: %s", command, err)
			return err
		}

		time.Sleep(300 * time.Millisecond)
	}

	log.Debugf("set swap file size: %d", size)
	return nil
}

func disableSwap() error {
	if err := exec.Command("swapoff", SwapFile).Run(); err != nil {
		log.Errorf("failed to execute swapoff: %s", err)
		return err
	}

	if err := os.Remove(SwapFile); err != nil {
		log.Errorf("failed to delete %s: %s", SwapFile, err)
		return err
	}

	return nil
}

const swapEntry = "si11::sysinit:/sbin/swapon " + SwapFile

func swapEntries(input string, enabled bool) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSuffix(input, "\n"), "\n") {
		if strings.TrimSpace(line) != swapEntry {
			lines = append(lines, line)
		}
	}
	if enabled {
		lines = append(lines, swapEntry)
	}
	return strings.Join(lines, "\n") + "\n"
}

func setInittab(enabled bool) error {
	input, err := os.ReadFile(InittabPath)
	if err != nil {
		return err
	}
	content := swapEntries(string(input), enabled)
	defer os.Remove(TempInittab)
	if err := os.WriteFile(TempInittab, []byte(content), 0644); err != nil {
		return err
	}
	return os.Rename(TempInittab, InittabPath)
}
