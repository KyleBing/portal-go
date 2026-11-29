package screenplay

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/KyleBing/portal-go/internal/apihelper"
	"github.com/KyleBing/portal-go/internal/db"
	"github.com/KyleBing/portal-go/internal/middleware"
	"github.com/KyleBing/portal-go/internal/response"
	"github.com/KyleBing/portal-go/internal/util"
	"github.com/gin-gonic/gin"
)

const dataName = "剧本"
const table = "screenplay"

// 正文上限（字符数），mediumtext 为 16MB 字节，留足 utf8mb4 余量
const contentMaxRunes = 1000000

// 允许的剧本状态，空字符串表示未设置
var statusOptions = map[string]bool{
	"":   true,
	"构思": true,
	"大纲": true,
	"初稿": true,
	"修改": true,
	"定稿": true,
}

// fieldLimit 字段长度上限（按字符数），与表结构保持一致
type fieldLimit struct {
	label string
	limit int
	value func(f entryForm) string
}

var fieldLimits = []fieldLimit{
	{"剧名", 200, func(f entryForm) string { return f.Title }},
	{"编剧", 200, func(f entryForm) string { return f.Author }},
	{"类型", 100, func(f entryForm) string { return f.Genre }},
	{"一句话梗概", 500, func(f entryForm) string { return f.Logline }},
	{"故事简介", 20000, func(f entryForm) string { return f.Synopsis }},
	{"联系方式", 500, func(f entryForm) string { return f.Contact }},
	{"正文", contentMaxRunes, func(f entryForm) string { return f.Content }},
}

// listColumns 列表接口返回的字段，不含正文
const listColumns = `id, title, author, genre, status, logline, word_count, scene_count, date_create, date_modify`

// Register mounts /screenplay routes.
func Register(r *gin.RouterGroup) {
	r.GET("/list", handleList)
	r.GET("/detail", handleDetail)
	r.POST("/add", handleAdd)
	r.POST("/duplicate", handleDuplicate)
	r.PUT("/modify", handleModify)
	r.DELETE("/delete", handleDelete)
}

// entryForm 新增 / 修改时提交的字段
type entryForm struct {
	Title      string
	Author     string
	Genre      string
	Status     string
	Logline    string
	Synopsis   string
	Contact    string
	Content    string
	WordCount  int64
	SceneCount int64
}

// readForm 读取并校验请求体
func readForm(body map[string]interface{}) (entryForm, error) {
	form := entryForm{
		Title:      strings.TrimSpace(apihelper.S(body, "title")),
		Author:     strings.TrimSpace(apihelper.S(body, "author")),
		Genre:      strings.TrimSpace(apihelper.S(body, "genre")),
		Status:     strings.TrimSpace(apihelper.S(body, "status")),
		Logline:    strings.TrimSpace(apihelper.S(body, "logline")),
		Synopsis:   strings.TrimSpace(apihelper.S(body, "synopsis")),
		Contact:    strings.TrimSpace(apihelper.S(body, "contact")),
		Content:    apihelper.S(body, "content"),
		WordCount:  apihelper.I(body, "word_count"),
		SceneCount: apihelper.I(body, "scene_count"),
	}
	if form.Title == "" {
		return form, errors.New("剧名不能为空")
	}
	if !statusOptions[form.Status] {
		return form, errors.New("剧本状态不正确")
	}
	if form.WordCount < 0 {
		form.WordCount = 0
	}
	if form.SceneCount < 0 {
		form.SceneCount = 0
	}
	for _, item := range fieldLimits {
		if utf8.RuneCountInString(item.value(form)) > item.limit {
			return form, fmt.Errorf("%s长度不能超过 %d 个字符", item.label, item.limit)
		}
	}
	return form, nil
}

func openDB(c *gin.Context) (*sql.DB, bool) {
	diary, err := db.Open(db.Diary)
	if err != nil {
		response.Error(c, err.Error(), err.Error())
		return nil, false
	}
	return diary, true
}

// readID 依次从 body、query 读取 id
func readID(c *gin.Context, body map[string]interface{}) int64 {
	id := apihelper.I(body, "id")
	if id <= 0 {
		id = int64(util.AtoiDefault(c.Query("id"), 0))
	}
	return id
}

func handleList(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	data, err := apihelper.QueryMaps(diary,
		`SELECT `+listColumns+` FROM `+table+` WHERE uid = ? ORDER BY date_modify DESC, id DESC`,
		user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"列表获取失败")
		return
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, data, "请求成功")
}

// handleDetail 返回单个剧本，含正文
func handleDetail(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	id := util.AtoiDefault(c.Query("id"), 0)
	if id <= 0 {
		response.Error(c, "", "参数错误，缺少 id")
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	row, err := apihelper.QueryMap(diary,
		`SELECT `+listColumns+`, synopsis, contact, content FROM `+table+` WHERE id = ? AND uid = ?`, id, user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"获取失败")
		return
	}
	if row == nil {
		response.Error(c, "", "该剧本不存在")
		return
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, row, "请求成功")
}

func handleAdd(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	form, err := readForm(apihelper.Body(c))
	if err != nil {
		response.Error(c, "", err.Error())
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	now := util.NowString()
	res, err := diary.Exec(`INSERT INTO `+table+`
		(uid, title, author, genre, status, logline, synopsis, contact, content, word_count, scene_count, date_create, date_modify)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		user.UID, form.Title, form.Author, form.Genre, form.Status, form.Logline, form.Synopsis, form.Contact,
		form.Content, form.WordCount, form.SceneCount, now, now)
	if err != nil {
		response.Error(c, err.Error(), dataName+"添加失败")
		return
	}
	id, _ := res.LastInsertId()
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, gin.H{"id": id, "date_modify": now}, "添加成功")
}

// handleDuplicate 复制一份剧本，剧名追加「副本」
func handleDuplicate(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	id := readID(c, apihelper.Body(c))
	if id <= 0 {
		response.Error(c, "", "参数错误，缺少 id")
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	now := util.NowString()
	res, err := diary.Exec(`INSERT INTO `+table+`
		(uid, title, author, genre, status, logline, synopsis, contact, content, word_count, scene_count, date_create, date_modify)
		SELECT uid, LEFT(CONCAT(title, ' 副本'), 200), author, genre, status, logline, synopsis, contact, content,
		       word_count, scene_count, ?, ?
		FROM `+table+` WHERE id = ? AND uid = ?`,
		now, now, id, user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"复制失败")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		response.Error(c, "", "该剧本不存在")
		return
	}
	newID, _ := res.LastInsertId()
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, gin.H{"id": newID}, "复制成功")
}

func handleModify(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	body := apihelper.Body(c)
	id := apihelper.I(body, "id")
	if id <= 0 {
		response.Error(c, "", "参数错误，缺少 id")
		return
	}
	form, err := readForm(body)
	if err != nil {
		response.Error(c, "", err.Error())
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	now := util.NowString()
	res, err := diary.Exec(`UPDATE `+table+` SET title = ?, author = ?, genre = ?, status = ?, logline = ?,
		synopsis = ?, contact = ?, content = ?, word_count = ?, scene_count = ?, date_modify = ?
		WHERE id = ? AND uid = ?`,
		form.Title, form.Author, form.Genre, form.Status, form.Logline, form.Synopsis, form.Contact,
		form.Content, form.WordCount, form.SceneCount, now, id, user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"保存失败")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 值未变化时 RowsAffected 也为 0，需再确认归属
		var count int
		if err := diary.QueryRow(`SELECT COUNT(1) FROM `+table+` WHERE id = ? AND uid = ?`, id, user.UID).Scan(&count); err != nil || count == 0 {
			response.Error(c, "", "该剧本不存在")
			return
		}
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, gin.H{"id": id, "date_modify": now}, "保存成功")
}

func handleDelete(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	id := readID(c, apihelper.Body(c))
	if id <= 0 {
		response.Error(c, "", "参数错误，缺少 id")
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	res, err := diary.Exec(`DELETE FROM `+table+` WHERE id = ? AND uid = ?`, id, user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"删除失败")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		response.Error(c, "", "该剧本不存在")
		return
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, nil, "删除成功")
}
