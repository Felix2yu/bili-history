package routers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/models"
	"bilibili-history-go/internal/services"
	"bilibili-history-go/internal/utils"

	"github.com/gin-gonic/gin"
)

// passportHTTPClient 复用连接池，登录/扫码接口不再每次新建 http.Client。
var passportHTTPClient = &http.Client{Timeout: 10 * time.Second}

func RegisterLoginRoutes(r *gin.RouterGroup) {
	login := r.Group("/login")
	{
		login.GET("/qrcode/generate", generateQRCode)
		login.GET("/qrcode/image", getQRCodeImage)
		login.GET("/qrcode/poll", pollScanStatus)
		login.POST("/logout", logout)
		login.GET("/check", checkLoginStatus)
		login.GET("/check-and-notify", checkAndNotify)
	}
}

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"

type QRCodeGenerateResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		URL       string `json:"url"`
		QRCodeKey string `json:"qrcode_key"`
	} `json:"data"`
}

func generateQRCode(c *gin.Context) {
	utils.LogInfo("开始生成二维码...")

	req, err := http.NewRequest("GET", "https://passport.bilibili.com/x/passport-login/web/qrcode/generate", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("网络请求失败: "+err.Error()))
		return
	}

	req.Header.Set("User-Agent", userAgent)

	client := passportHTTPClient
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("网络请求失败: "+err.Error()))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("读取响应失败: "+err.Error()))
		return
	}

	var result QRCodeGenerateResponse
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("解析响应失败: "+err.Error()))
		return
	}

	if result.Code != 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(fmt.Sprintf("B站API返回错误: %s", result.Message)))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(map[string]string{
		"qrcode_key": result.Data.QRCodeKey,
		"url":        result.Data.URL,
	}))
}

func getQRCodeImage(c *gin.Context) {
	c.JSON(http.StatusNotFound, models.ErrorResponse("二维码图片接口暂未实现"))
}

type QRCodePollResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Code         int    `json:"code"`
		Message      string `json:"message"`
		URL          string `json:"url"`
		RefreshToken string `json:"refresh_token"`
		Timestamp    int64  `json:"timestamp"`
		CookieInfo   struct {
			Cookies []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"cookies"`
		} `json:"cookie_info"`
	} `json:"data"`
}

func pollScanStatus(c *gin.Context) {
	qrcodeKey := c.Query("qrcode_key")
	if qrcodeKey == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("缺少必要的qrcode_key参数"))
		return
	}

	utils.LogInfo("开始轮询扫码状态，qrcode_key: %s", qrcodeKey)

	req, err := http.NewRequest("GET", "https://passport.bilibili.com/x/passport-login/web/qrcode/poll", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("网络请求失败: "+err.Error()))
		return
	}

	q := req.URL.Query()
	q.Add("qrcode_key", qrcodeKey)
	req.URL.RawQuery = q.Encode()
	req.Header.Set("User-Agent", userAgent)

	client := passportHTTPClient
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("网络请求失败: "+err.Error()))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("读取响应失败: "+err.Error()))
		return
	}

	var result QRCodePollResponse
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("解析响应失败: "+err.Error()))
		return
	}

	if result.Code != 0 {
		c.JSON(http.StatusOK, gin.H{
			"status": "error",
			"data": map[string]interface{}{
				"code":      result.Code,
				"message":   result.Message,
				"timestamp": time.Now().Unix(),
			},
		})
		return
	}

	if result.Data.Code == 0 {
		cookies := make(map[string]string)

		for _, cookie := range result.Data.CookieInfo.Cookies {
			cookies[cookie.Name] = cookie.Value
		}

		if result.Data.URL != "" {
			parseURLCookies(result.Data.URL, cookies)
		}

		saveCookies(cookies)
		utils.LogInfo("登录成功，cookies已保存")
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": map[string]interface{}{
			"code":      result.Data.Code,
			"message":   result.Data.Message,
			"timestamp": time.Now().Unix(),
		},
	})
}

func parseURLCookies(rawURL string, cookies map[string]string) {
	if !strings.Contains(rawURL, "?") {
		return
	}

	query := rawURL[strings.Index(rawURL, "?")+1:]
	for _, param := range strings.Split(query, "&") {
		if strings.Contains(param, "=") {
			parts := strings.SplitN(param, "=", 2)
			name := parts[0]
			value := parts[1]
			if name == "DedeUserID" || name == "DedeUserID__ckMd5" || name == "SESSDATA" || name == "bili_jct" {
				cookies[name] = value
			}
		}
	}
}

func saveCookies(cookies map[string]string) {
	cfg, err := config.LoadConfig()
	if err != nil {
		utils.LogError("加载配置失败: %v", err)
		return
	}

	if sessdata, ok := cookies["SESSDATA"]; ok {
		cfg.SESSDATA = sessdata
	}
	if biliJct, ok := cookies["bili_jct"]; ok {
		cfg.BiliJct = biliJct
	}
	if dedeUserID, ok := cookies["DedeUserID"]; ok {
		cfg.DedeUserID = dedeUserID
	}
	if dedeUserIDCkMd5, ok := cookies["DedeUserID__ckMd5"]; ok {
		cfg.DedeUserIDCkMd5 = dedeUserIDCkMd5
	}

	if err := config.SaveConfig(cfg); err != nil {
		utils.LogError("保存配置失败: %v", err)
	}
}

func logout(c *gin.Context) {
	cfg, err := config.LoadConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("加载配置失败"))
		return
	}

	cfg.SESSDATA = ""
	if err := config.SaveConfig(cfg); err != nil {
		// 内存里的 SESSDATA 已经清掉了，落盘失败意味着重启后会复活
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("退出登录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "已成功退出登录",
	})
}

func checkLoginStatus(c *gin.Context) {
	cfg, _ := config.LoadConfig()
	if cfg == nil || cfg.SESSDATA == "" {
		c.JSON(http.StatusOK, gin.H{
			"code":    -101,
			"message": "未登录",
			"ttl":     1,
			"data":    nil,
		})
		return
	}

	req, err := http.NewRequest("GET", "https://api.bilibili.com/x/web-interface/nav", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("请求失败: "+err.Error()))
		return
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Cookie", fmt.Sprintf("SESSDATA=%s", cfg.SESSDATA))

	client := passportHTTPClient
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("网络请求失败: "+err.Error()))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("读取响应失败: "+err.Error()))
		return
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusBadGateway, models.ErrorResponse("上游返回的不是合法 JSON: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, result)
}

type navResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *struct {
		IsLoggedIn bool   `json:"isLogin"`
		Username   string `json:"uname"`
	} `json:"data"`
}

func checkAndNotify(c *gin.Context) {
	cfg, _ := config.LoadConfig()
	if cfg == nil || cfg.SESSDATA == "" {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"message": "SESSDATA 未配置",
			"data": map[string]interface{}{
				"valid":    false,
				"notified": false,
			},
		})
		return
	}

	req, err := http.NewRequest("GET", "https://api.bilibili.com/x/web-interface/nav", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("请求失败: "+err.Error()))
		return
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Cookie", fmt.Sprintf("SESSDATA=%s", cfg.SESSDATA))

	client := passportHTTPClient
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("网络请求失败: "+err.Error()))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("读取响应失败: "+err.Error()))
		return
	}

	var nav navResponse
	if err := json.Unmarshal(body, &nav); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("解析响应失败: "+err.Error()))
		return
	}

	// code 0 = 登录有效, -101 = 未登录/过期, -6 = cookie 过期
	// Data 是指针，code==0 也可能为 null（{"code":0,"data":null}）。
	var username string
	if nav.Data != nil {
		username = nav.Data.Username
	}

	if nav.Code == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "SESSDATA 有效",
			"data": map[string]interface{}{
				"valid":    true,
				"notified": false,
				"username": username,
			},
		})
		return
	}

	// SESSDATA 失效，尝试发送通知
	sendErr := services.SendSessdataExpiredNotification(username)
	wasNotified := sendErr == nil
	if sendErr != nil {
		utils.LogWarning("SESSDATA 过期通知发送失败: %v", sendErr)
	}

	utils.LogWarning("SESSDATA 已失效 (code=%d)，已触发通知: %v", nav.Code, wasNotified)

	c.JSON(http.StatusOK, gin.H{
		"status":  "error",
		"message": "SESSDATA 已失效",
		"data": map[string]interface{}{
			"valid":    false,
			"notified": wasNotified,
			"username": username,
		},
	})
}
