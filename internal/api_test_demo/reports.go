package api_test_demo

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type report struct {
	ID    string `json:"id"`
	Date  string `json:"date"`
	Title string `json:"title"`
}

var reports = []report{
	{ID: "RPT-101", Date: "2026-12-01", Title: "登录回归"},
	{ID: "RPT-102", Date: "2026-12-01", Title: "分页回归"},
	{ID: "RPT-103", Date: "2026-12-02", Title: "报价回归"},
}

func listReports(c *gin.Context) {
	c.JSON(http.StatusOK, response{Message: "查询成功", Data: reports})
}

func getReport(c *gin.Context) {
	id := c.Param("id")
	for _, r := range reports {
		if strings.EqualFold(r.ID, id) {
			c.JSON(http.StatusOK, response{Message: "查询成功", Data: r})
			return
		}
	}
	c.JSON(http.StatusNotFound, response{Code: 1004, Message: "报告不存在", Err: "report_not_found"})
}

func summarizeReports(c *gin.Context) {
	var query struct {
		Date string `form:"date" binding:"required,datetime=2006-01-02"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "date 须为 YYYY-MM-DD 格式的日期", Err: "invalid_request"})
		return
	}
	count := 0
	for _, r := range reports {
		day, err := time.Parse(time.DateOnly, r.Date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, response{Code: 2001, Message: "报告汇总失败", Err: "report_summary_failed"})
			return
		}
		if day.Format(time.DateOnly) == query.Date {
			count++
		}
	}
	c.JSON(http.StatusOK, response{Message: "汇总成功", Data: gin.H{"date": query.Date, "count": count}})
}

// 导出和同步固定返回错误，供 WellTest 验证失败响应，不执行实际操作。
func exportReports(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, response{Code: 2002, Message: "报告导出失败", Err: "report_export_failed"})
}

func syncReports(c *gin.Context) {
	c.JSON(http.StatusServiceUnavailable, response{Code: 2003, Message: "报告同步服务暂不可用", Err: "report_sync_unavailable"})
}
