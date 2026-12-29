package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/piscsi/piscsi/go/piscsi-web/internal/config"
	pb "github.com/piscsi/piscsi/go/proto"
)

type flushClient func(*pb.PbCommand) (*pb.PbResult, error)

func (f flushClient) SendCommand(cmd *pb.PbCommand) (*pb.PbResult, error) {
	return f(cmd)
}

func TestManualFlush(t *testing.T) {
	for _, ok := range []bool{true, false} {
		s, _ := newUploadTestServer(t, 1024)
		s.config.PiscsiToken = "fixture"
		calls := 0
		s.piscsiClient = flushClient(func(cmd *pb.PbCommand) (*pb.PbResult, error) {
			calls++
			if cmd.Operation != pb.PbOperation_FLUSH_DISKS || cmd.Params["token"] != "fixture" {
				t.Fatal("manual flush did not send the authenticated cache command")
			}
			if !ok {
				return nil, errors.New("daemon unreachable")
			}
			return &pb.PbResult{Status: true}, nil
		})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/scsi/flush", nil)
		s.handleFlushDisks(c)
		if calls != 1 || w.Code != http.StatusSeeOther || len(w.Result().Cookies()) == 0 {
			t.Fatal("manual flush did not return to the dashboard")
		}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(w.Result().Cookies()[0])
		session, err := s.sessionStore.Get(req, "piscsi_session")
		if err != nil {
			t.Fatal(err)
		}
		success, failure := GetFlashesForTemplate(session)
		if (success != "") != ok || (failure != "") == ok {
			t.Fatalf("unexpected flush result: %q %q", success, failure)
		}
	}
}

func TestFlushBeforeDownload(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "disk.hds")
	for _, tc := range []struct {
		source string
		ok     bool
		want   string
	}{
		{"images", true, "fresh"},
		{"images", false, ""},
		{"shared", false, "old"},
		{"config", false, "old"},
	} {
		if err := os.WriteFile(file, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		s := &Server{config: &config.Config{BaseDir: dir, SharedDir: dir, ConfigDir: dir}}
		calls := 0
		s.piscsiClient = flushClient(func(cmd *pb.PbCommand) (*pb.PbResult, error) {
			calls++
			if cmd.Operation != pb.PbOperation_FLUSH_DISKS {
				t.Fatalf("unexpected operation %v", cmd.Operation)
			}
			if tc.ok {
				if err := os.WriteFile(file, []byte("fresh"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			return &pb.PbResult{Status: tc.ok, Msg: "test failure"}, nil
		})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/files/download_image?file=disk.hds&source="+tc.source, nil)
		s.handleFilesDownload(c)
		if (tc.source == "images" && calls != 1) || (tc.source != "images" && calls != 0) {
			t.Fatalf("%s made %d flush calls", tc.source, calls)
		}
		if tc.want == "" {
			if w.Code != http.StatusServiceUnavailable || w.Header().Get("Content-Disposition") != "" {
				t.Fatal("download continued after flush failure")
			}
		} else if w.Code != http.StatusOK || w.Body.String() != tc.want {
			t.Fatalf("got %d %q, want %q", w.Code, w.Body.String(), tc.want)
		}
	}
}
