package passwordvault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/KyleBing/portal-go/internal/apihelper"
	"github.com/KyleBing/portal-go/internal/db"
	"github.com/KyleBing/portal-go/internal/middleware"
	"github.com/KyleBing/portal-go/internal/response"
	"github.com/KyleBing/portal-go/internal/util"
	"github.com/gin-gonic/gin"
)

const dataName = "密码"
const table = "password_vault"

// 密文前缀，便于以后更换算法时区分版本
const cipherPrefix = "v1:"

// fieldLimit 字段长度上限（按字符数），与表结构保持一致
type fieldLimit struct {
	label string
	limit int
	value func(f entryForm) string
}

var fieldLimits = []fieldLimit{
	{"名称", 100, func(f entryForm) string { return f.Name }},
	{"网址", 500, func(f entryForm) string { return f.Website }},
	{"账号", 200, func(f entryForm) string { return f.Username }},
	{"密码", 500, func(f entryForm) string { return f.Password }},
	{"分组", 50, func(f entryForm) string { return f.GroupName }},
	{"备注", 2000, func(f entryForm) string { return f.Note }},
}

// listColumns 列表接口返回的字段，不含密码
const listColumns = `id, name, website, username, group_name, note, date_create, date_modify,
	(password_enc IS NOT NULL AND password_enc <> '') AS has_password`

// Register mounts /password-vault routes.
func Register(r *gin.RouterGroup) {
	r.GET("/list", handleList)
	r.GET("/detail", handleDetail)
	r.POST("/add", handleAdd)
	r.PUT("/modify", handleModify)
	r.DELETE("/delete", handleDelete)
}

// vaultKey 加密密钥：优先 PASSWORD_VAULT_SECRET，未配置时回退 JWT_SECRET。
// 注意：密钥变更后已有密文将无法解密。
func vaultKey() ([]byte, error) {
	secret := strings.TrimSpace(os.Getenv("PASSWORD_VAULT_SECRET"))
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	}
	if secret == "" {
		return nil, errors.New("未配置 PASSWORD_VAULT_SECRET / JWT_SECRET")
	}
	sum := sha256.Sum256([]byte("diary-password-vault:" + secret))
	return sum[:], nil
}

// newGCM 构建 AES-256-GCM
func newGCM() (cipher.AEAD, error) {
	key, err := vaultKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// encrypt 加密明文，uid 作为附加数据，防止密文被挪用到其它用户下
func encrypt(plain string, uid int64) (string, error) {
	if plain == "" {
		return "", nil
	}
	gcm, err := newGCM()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), uidAAD(uid))
	return cipherPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// decrypt 解密 encrypt 生成的密文
func decrypt(enc string, uid int64) (string, error) {
	if enc == "" {
		return "", nil
	}
	if !strings.HasPrefix(enc, cipherPrefix) {
		return "", errors.New("未知的密文格式")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, cipherPrefix))
	if err != nil {
		return "", err
	}
	gcm, err := newGCM()
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("密文长度错误")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], uidAAD(uid))
	if err != nil {
		return "", errors.New("解密失败，服务端密钥可能已变更")
	}
	return string(plain), nil
}

func uidAAD(uid int64) []byte {
	return []byte("uid:" + strconv.FormatInt(uid, 10))
}

// entryForm 新增 / 修改时提交的字段
type entryForm struct {
	Name      string
	Website   string
	Username  string
	Password  string
	GroupName string
	Note      string
}

// readForm 读取并校验请求体
func readForm(body map[string]interface{}) (entryForm, error) {
	form := entryForm{
		Name:      strings.TrimSpace(apihelper.S(body, "name")),
		Website:   strings.TrimSpace(apihelper.S(body, "website")),
		Username:  strings.TrimSpace(apihelper.S(body, "username")),
		Password:  apihelper.S(body, "password"),
		GroupName: strings.TrimSpace(apihelper.S(body, "group_name")),
		Note:      strings.TrimSpace(apihelper.S(body, "note")),
	}
	if form.Name == "" {
		return form, errors.New("名称不能为空")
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

// normalizeHasPassword MySQL 返回的布尔表达式为 0/1，统一转为 bool
func normalizeHasPassword(row map[string]interface{}) {
	row["has_password"] = apihelper.MapInt(row, "has_password") == 1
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
		`SELECT `+listColumns+` FROM `+table+` WHERE uid = ? ORDER BY group_name ASC, name ASC, id ASC`,
		user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"列表获取失败")
		return
	}
	for _, row := range data {
		normalizeHasPassword(row)
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, data, "请求成功")
}

// handleDetail 返回单条记录及解密后的密码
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
		`SELECT `+listColumns+`, password_enc FROM `+table+` WHERE id = ? AND uid = ?`, id, user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"获取失败")
		return
	}
	if row == nil {
		response.Error(c, "", "该条目不存在")
		return
	}
	plain, err := decrypt(apihelper.MapStr(row, "password_enc"), user.UID)
	if err != nil {
		response.Error(c, err.Error(), err.Error())
		return
	}
	delete(row, "password_enc")
	normalizeHasPassword(row)
	row["password"] = plain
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
	enc, err := encrypt(form.Password, user.UID)
	if err != nil {
		response.Error(c, err.Error(), dataName+"加密失败")
		return
	}
	diary, ok := openDB(c)
	if !ok {
		return
	}
	now := util.NowString()
	apihelper.OperateReturnID(c, diary, user.UID, dataName, "添加",
		`INSERT INTO `+table+` (uid, name, website, username, password_enc, group_name, note, date_create, date_modify)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		user.UID, form.Name, form.Website, form.Username, enc, form.GroupName, form.Note, now, now)
}

// handleModify 修改条目；请求体不带 password 字段时保留原密码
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
	query := `UPDATE ` + table + ` SET name = ?, website = ?, username = ?, group_name = ?, note = ?, date_modify = ?`
	args := []interface{}{form.Name, form.Website, form.Username, form.GroupName, form.Note, now}
	if apihelper.Has(body, "password") {
		enc, err := encrypt(form.Password, user.UID)
		if err != nil {
			response.Error(c, err.Error(), dataName+"加密失败")
			return
		}
		query += `, password_enc = ?`
		args = append(args, enc)
	}
	query += ` WHERE id = ? AND uid = ?`
	args = append(args, id, user.UID)

	res, err := diary.Exec(query, args...)
	if err != nil {
		response.Error(c, err.Error(), dataName+"修改失败")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 值未变化时 RowsAffected 也为 0，需再确认条目归属
		var count int
		if err := diary.QueryRow(`SELECT COUNT(1) FROM `+table+` WHERE id = ? AND uid = ?`, id, user.UID).Scan(&count); err != nil || count == 0 {
			response.Error(c, "", "该条目不存在")
			return
		}
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, gin.H{"id": id}, "修改成功")
}

func handleDelete(c *gin.Context) {
	user, ok := middleware.RequireUser(c)
	if !ok {
		return
	}
	id := apihelper.I(apihelper.Body(c), "id")
	if id <= 0 {
		id = int64(util.AtoiDefault(c.Query("id"), 0))
	}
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
		response.Error(c, "", "该条目不存在")
		return
	}
	util.UpdateUserLastLoginTime(user.UID)
	response.Success(c, nil, "删除成功")
}
