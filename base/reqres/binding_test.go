package reqres

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ilaziness/gokit/base/errcode"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	if err := InitBindingTrans(); err != nil {
		panic(err)
	}
	m.Run()
}

type createReq struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

func TestCallServiceBindErrorTranslated(t *testing.T) {
	r := gin.New()
	r.POST("/user", func(c *gin.Context) {
		CallServiceNoRes(c, createReq{}, func(_ context.Context, _ *createReq) error {
			return nil
		})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(`{"email":"bad"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var resp Format
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v body=%s", err, w.Body.String())
	}
	if resp.Code != errcode.ReqErr.Code {
		t.Fatalf("code = %d, want %d, body=%s", resp.Code, errcode.ReqErr.Code, w.Body.String())
	}
	if !strings.Contains(resp.Message, "name为必填字段") {
		t.Fatalf("message = %q, want name required text", resp.Message)
	}
	if !strings.Contains(resp.Message, "email必须是一个有效的邮箱") {
		t.Fatalf("message = %q, want email text", resp.Message)
	}
	if strings.Contains(resp.Message, "Key:") {
		t.Fatalf("message still contains raw validator text: %q", resp.Message)
	}
}

func TestCallServiceBindSuccess(t *testing.T) {
	r := gin.New()
	r.POST("/user", func(c *gin.Context) {
		CallServiceNoRes(c, createReq{}, func(_ context.Context, req *createReq) error {
			if req.Name != "ann" || req.Email != "ann@example.com" {
				t.Fatalf("bound req = %+v", req)
			}
			return nil
		})
	})

	w := httptest.NewRecorder()
	body := `{"name":"ann","email":"ann@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var resp Format
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v body=%s", err, w.Body.String())
	}
	if resp.Code != successCode {
		t.Fatalf("code = %d, want %d, body=%s", resp.Code, successCode, w.Body.String())
	}
}

func TestCallServiceQueryAndURITranslated(t *testing.T) {
	r := gin.New()
	r.GET("/user/:id", func(c *gin.Context) {
		type req struct {
			ID   int    `uri:"id" binding:"required"`
			Name string `form:"name" binding:"required"`
		}
		CallServiceNoRes(c, req{}, func(_ context.Context, _ *req) error {
			return nil
		}, BindTypeURI, BindTypeQuery)
	})

	assertMsg := func(path, want string) {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		r.ServeHTTP(w, req)

		var resp Format
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode response: %v body=%s", err, w.Body.String())
		}
		if resp.Code != errcode.ReqErr.Code {
			t.Fatalf("path %s code = %d, want %d, body=%s", path, resp.Code, errcode.ReqErr.Code, w.Body.String())
		}
		if !strings.Contains(resp.Message, want) {
			t.Fatalf("path %s message = %q, want %q", path, resp.Message, want)
		}
	}

	assertMsg("/user/0", "id为必填字段")
	assertMsg("/user/1", "name为必填字段")
}

func TestCallServiceQueryAndURISuccess(t *testing.T) {
	r := gin.New()
	r.GET("/user/:id", func(c *gin.Context) {
		type req struct {
			ID   int    `uri:"id" binding:"required"`
			Name string `form:"name" binding:"required"`
		}
		CallService(c, req{}, func(_ context.Context, in *req) (*req, error) {
			return in, nil
		}, BindTypeURI, BindTypeQuery)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/user/7?name=ann", nil)
	r.ServeHTTP(w, req)

	var resp Format
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v body=%s", err, w.Body.String())
	}
	if resp.Code != successCode {
		t.Fatalf("code = %d, want %d, body=%s", resp.Code, successCode, w.Body.String())
	}
	raw, _ := json.Marshal(resp.Data)
	if !strings.Contains(string(raw), `"ID":7`) || !strings.Contains(string(raw), `"Name":"ann"`) {
		t.Fatalf("data = %s, want ID=7 Name=ann", raw)
	}
}

func TestTranslateBindErrorPassthrough(t *testing.T) {
	raw := json.Unmarshal([]byte(`{`), &struct{}{})
	if got := TranslateBindError(raw); got != raw {
		t.Fatalf("non-validation error changed: got %v want %v", got, raw)
	}
	if TranslateBindError(nil) != nil {
		t.Fatal("nil error should stay nil")
	}
}
