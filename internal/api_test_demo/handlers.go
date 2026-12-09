package api_test_demo

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	demoUsername = "welltest"
	demoPassword = "DemoLogin2026!"
	itemCount    = 25
)

type response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     string `json:"err"`
	Data    any    `json:"data,omitempty"`
}

type credentials struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func bindJSON(c *gin.Context, input any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	// Gin binds the first JSON value. Check the cached body to reject trailing data.
	return c.ShouldBindBodyWithJSON(input) == nil && json.Valid(c.GetUint8Slice(gin.BodyBytesKey))
}

func login(c *gin.Context) {
	var input credentials
	if !bindJSON(c, &input) {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "请提供包含非空字符串 username 和 password 的 JSON 对象", Err: "invalid_request"})
		return
	}
	if input.Username != demoUsername || input.Password != demoPassword {
		c.JSON(http.StatusUnauthorized, response{Code: 1002, Message: "账号或密码错误", Err: "invalid_credentials"})
		return
	}
	c.JSON(http.StatusOK, response{Message: "登录成功"})
}

type item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func demoItem(id int) item {
	return item{ID: id, Name: fmt.Sprintf("测试项 %02d", id)}
}

type itemPage struct {
	Items      []item `json:"items"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
	Total      int    `json:"total"`
	TotalPages int    `json:"totalPages"`
}

type paginationQuery struct {
	// Each parameter accepts exactly one value, including when supplied by default.
	Page     [1]int `form:"page,default=1" binding:"dive,min=1"`
	PageSize [1]int `form:"pageSize,default=10" binding:"dive,min=1,max=100"`
}

func listItems(c *gin.Context) {
	var query paginationQuery
	if err := c.ShouldBind(&query); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "page 须为正整数，pageSize 须为 1 至 100 的整数，每个参数只能传一次", Err: "invalid_request"})
		return
	}

	page, pageSize := query.Page[0], query.PageSize[0]
	result := itemPage{Items: []item{}, Page: page, PageSize: pageSize, Total: itemCount, TotalPages: (itemCount + pageSize - 1) / pageSize}
	if page <= result.TotalPages {
		offset := (page - 1) * pageSize
		for id := offset + 1; id <= min(offset+pageSize, itemCount); id++ {
			result.Items = append(result.Items, demoItem(id))
		}
	}
	c.JSON(http.StatusOK, response{Message: "查询成功", Data: result})
}
