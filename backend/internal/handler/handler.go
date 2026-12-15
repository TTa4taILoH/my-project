package handler

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/TTa4taILoH/my-project/backend/internal/db/sqlcgen"
	"github.com/TTa4taILoH/my-project/backend/internal/middleware"
	"github.com/TTa4taILoH/my-project/backend/internal/storage"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct {
	DB        *pgxpool.Pool
	Queries   *sqlcgen.Queries
	JWTSecret string
	Files     *storage.Store
	MaxUpload int64
}

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	api := r.Group("/api/v1")
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.GET("/categories", h.Categories)
	api.GET("/products", h.ListProducts)
	api.GET("/products/:id", h.GetProduct)
	protected := api.Group("")
	protected.Use(middleware.Auth(h.JWTSecret))
	protected.GET("/users/me", h.Me)
	protected.POST("/products", h.CreateProduct)
	protected.PUT("/products/:id", h.UpdateProduct)
	protected.DELETE("/products/:id", h.DeleteProduct)
	protected.POST("/products/:id/images", h.UploadImage)
	protected.DELETE("/products/:id/images/:imageID", h.DeleteImage)
	return r
}
func (h *Handler) Register(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil || !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
		c.JSON(400, gin.H{"error": "valid email and password (at least 8 characters) are required"})
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": "could not hash password"})
		return
	}
	var id int64
	var created time.Time
	err = h.DB.QueryRow(c, inSQLUserInsert, in.Email, string(hash)).Scan(&id, &created)
	if err != nil {
		c.JSON(409, gin.H{"error": "email is already registered"})
		return
	}
	c.JSON(201, gin.H{"user": gin.H{"id": id, "email": in.Email, "created_at": created}})
}

const inSQLUserInsert = `INSERT INTO users(email,password_hash) VALUES($1,$2) RETURNING id,created_at`

func (h *Handler) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "email and password are required"})
		return
	}
	var id int64
	var hash string
	err := h.DB.QueryRow(c, `SELECT id,password_hash FROM users WHERE email=$1`, strings.ToLower(strings.TrimSpace(in.Email))).Scan(&id, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		c.JSON(401, gin.H{"error": "invalid email or password"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": id, "exp": time.Now().Add(24 * time.Hour).Unix(), "iat": time.Now().Unix()})
	signed, err := token.SignedString([]byte(h.JWTSecret))
	if err != nil {
		c.JSON(500, gin.H{"error": "could not create token"})
		return
	}
	c.JSON(200, gin.H{"token": signed, "token_type": "Bearer", "expires_in": 86400})
}
func userID(c *gin.Context) int64 { v, _ := c.Get("userID"); id, _ := v.(int64); return id }
func (h *Handler) Me(c *gin.Context) {
	var id int64
	var email string
	var created time.Time
	err := h.DB.QueryRow(c, `SELECT id,email,created_at FROM users WHERE id=$1`, userID(c)).Scan(&id, &email, &created)
	if err != nil {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	c.JSON(200, gin.H{"id": id, "email": email, "created_at": created})
}
func (h *Handler) Categories(c *gin.Context) {
	rows, err := h.DB.Query(c, `SELECT id,name FROM categories ORDER BY name`)
	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id int64
		var name string
		if rows.Scan(&id, &name) == nil {
			out = append(out, gin.H{"id": id, "name": name})
		}
	}
	c.JSON(200, out)
}

type productInput struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	CategoryID  int64   `json:"category_id"`
}

func validProduct(p productInput) bool {
	return len(strings.TrimSpace(p.Title)) >= 2 && len(p.Title) <= 160 && p.Price >= 0 && p.CategoryID > 0
}
func (h *Handler) CreateProduct(c *gin.Context) {
	var p productInput
	if c.ShouldBindJSON(&p) != nil || !validProduct(p) {
		c.JSON(400, gin.H{"error": "title (2-160 chars), non-negative price and category_id are required"})
		return
	}

	price := pgtype.Numeric{}
	if err := price.Scan(strconv.FormatFloat(p.Price, 'f', 2, 64)); err != nil {
		c.JSON(400, gin.H{"error": "invalid price"})
		return
	}

	id, err := h.Queries.CreateProduct(c, sqlcgen.CreateProductParams{
		Title:       strings.TrimSpace(p.Title),
		Description: p.Description,
		Price:       price,
		CategoryID:  p.CategoryID,
		SellerID:    userID(c),
	})
	if err != nil {
		c.JSON(400, gin.H{"error": "could not create product; check category_id"})
		return
	}

	c.JSON(201, gin.H{"id": id, "message": "product created"})
}
func (h *Handler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid product id"})
		return
	}
	var p productInput
	if c.ShouldBindJSON(&p) != nil || !validProduct(p) {
		c.JSON(400, gin.H{"error": "invalid product data"})
		return
	}
	tag, err := h.DB.Exec(c, `UPDATE products SET title=$1,description=$2,price=$3,category_id=$4 WHERE id=$5 AND seller_id=$6`, strings.TrimSpace(p.Title), p.Description, p.Price, p.CategoryID, id, userID(c))
	if err != nil {
		c.JSON(400, gin.H{"error": "could not update product"})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(404, gin.H{"error": "product not found or not owned by user"})
		return
	}
	c.JSON(200, gin.H{"message": "product updated"})
}
func (h *Handler) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid product id"})
		return
	}
	rows, err := h.DB.Query(c, `SELECT object_key FROM product_images WHERE product_id=$1 AND EXISTS(SELECT 1 FROM products WHERE id=$1 AND seller_id=$2)`, id, userID(c))
	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}
	keys := []string{}
	for rows.Next() {
		var k string
		if rows.Scan(&k) == nil {
			keys = append(keys, k)
		}
	}
	rows.Close()
	// Remove objects before cascading their metadata. If MinIO is unavailable,
	// abort and leave the product plus image keys in PostgreSQL for a retry.
	for _, k := range keys {
		ctx, cancel := context.WithTimeout(c, 5*time.Second)
		deleteErr := h.Files.Delete(ctx, k)
		cancel()
		if deleteErr != nil {
			c.JSON(502, gin.H{"error": "could not delete product images from object storage; product was preserved"})
			return
		}
	}
	tag, err := h.DB.Exec(c, `DELETE FROM products WHERE id=$1 AND seller_id=$2`, id, userID(c))
	if err != nil {
		c.JSON(500, gin.H{"error": "could not delete product"})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(404, gin.H{"error": "product not found or not owned by user"})
		return
	}
	c.JSON(200, gin.H{"message": "product deleted"})
}
func (h *Handler) ListProducts(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	limit := int64(20)
	offset := int64(0)
	if n, e := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 64); e == nil && n > 0 {
		limit = n
	}
	if limit > 100 {
		limit = 100
	}
	if n, e := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64); e == nil && n >= 0 {
		offset = n
	}
	var category any
	if s := c.Query("category_id"); s != "" {
		n, e := strconv.ParseInt(s, 10, 64)
		if e != nil {
			c.JSON(400, gin.H{"error": "invalid category_id"})
			return
		}
		category = n
	}
	var minPrice, maxPrice any
	if s := c.Query("min_price"); s != "" {
		v, e := strconv.ParseFloat(s, 64)
		if e != nil || v < 0 {
			c.JSON(400, gin.H{"error": "invalid min_price"})
			return
		}
		minPrice = v
	}
	if s := c.Query("max_price"); s != "" {
		v, e := strconv.ParseFloat(s, 64)
		if e != nil || v < 0 {
			c.JSON(400, gin.H{"error": "invalid max_price"})
			return
		}
		maxPrice = v
	}
	if minPrice != nil && maxPrice != nil && minPrice.(float64) > maxPrice.(float64) {
		c.JSON(400, gin.H{"error": "min_price cannot be greater than max_price"})
		return
	}
	rows, err := h.DB.Query(c, `SELECT p.id,p.title,p.description,p.price,p.category_id,c.name,p.seller_id,p.created_at FROM products p JOIN categories c ON c.id=p.category_id WHERE ($1='' OR p.title ILIKE '%'||$1||'%') AND ($2::bigint IS NULL OR p.category_id=$2) AND ($3::numeric IS NULL OR p.price >= $3) AND ($4::numeric IS NULL OR p.price <= $4) ORDER BY p.created_at DESC LIMIT $5 OFFSET $6`, q, category, minPrice, maxPrice, limit, offset)
	if err != nil {
		c.JSON(500, gin.H{"error": "database query failed"})
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, cat, seller int64
		var title, desc, catName string
		var price float64
		var created time.Time
		if rows.Scan(&id, &title, &desc, &price, &cat, &catName, &seller, &created) == nil {
			items = append(items, gin.H{"id": id, "title": title, "description": desc, "price": price, "category_id": cat, "category": catName, "seller_id": seller, "created_at": created})
		}
	}
	c.JSON(200, gin.H{"items": items, "limit": limit, "offset": offset})
}
func (h *Handler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid product id"})
		return
	}
	var title, desc, catName string
	var price float64
	var cat, seller int64
	var created time.Time
	err = h.DB.QueryRow(c, `SELECT p.title,p.description,p.price,p.category_id,c.name,p.seller_id,p.created_at FROM products p JOIN categories c ON c.id=p.category_id WHERE p.id=$1`, id).Scan(&title, &desc, &price, &cat, &catName, &seller, &created)
	if err != nil {
		c.JSON(404, gin.H{"error": "product not found"})
		return
	}
	rows, err := h.DB.Query(c, `SELECT id,object_key FROM product_images WHERE product_id=$1 ORDER BY id`, id)
	if err != nil {
		c.JSON(500, gin.H{"error": "could not load images"})
		return
	}
	defer rows.Close()
	images := []gin.H{}
	for rows.Next() {
		var iid int64
		var key string
		if rows.Scan(&iid, &key) == nil {
			ctx, cancel := context.WithTimeout(c, 5*time.Second)
			u, e := h.Files.URL(ctx, key)
			cancel()
			if e == nil {
				images = append(images, gin.H{"id": iid, "url": u})
			}
		}
	}
	c.JSON(200, gin.H{"id": id, "title": title, "description": desc, "price": price, "category_id": cat, "category": catName, "seller_id": seller, "created_at": created, "images": images})
}
func (h *Handler) UploadImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid product id"})
		return
	}
	var owner int64
	if h.DB.QueryRow(c, `SELECT seller_id FROM products WHERE id=$1`, id).Scan(&owner) != nil || owner != userID(c) {
		c.JSON(404, gin.H{"error": "product not found or not owned by user"})
		return
	}
	f, err := c.FormFile("image")
	if err != nil {
		c.JSON(400, gin.H{"error": "multipart field 'image' is required"})
		return
	}
	if f.Size > h.MaxUpload {
		c.JSON(413, gin.H{"error": "image is too large"})
		return
	}
	ext := strings.ToLower(filepath.Ext(f.Filename))
	allowed := map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp"}
	contentType, ok := allowed[ext]
	if !ok {
		c.JSON(400, gin.H{"error": "only jpg, png and webp are allowed"})
		return
	}
	file, err := f.Open()
	if err != nil {
		c.JSON(400, gin.H{"error": "cannot read upload"})
		return
	}
	defer file.Close()

	// Do not trust the client-provided filename or Content-Type. Inspect the
	// actual file signature and require it to match the allowed extension.
	header := make([]byte, 512)
	n, readErr := io.ReadFull(file, header)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		c.JSON(400, gin.H{"error": "cannot inspect uploaded image"})
		return
	}
	detectedType := http.DetectContentType(header[:n])
	if detectedType != contentType {
		c.JSON(400, gin.H{"error": "file content does not match an allowed image type"})
		return
	}
	if seeker, ok := file.(interface {
		Seek(int64, int) (int64, error)
	}); ok {
		if _, err := seeker.Seek(0, 0); err != nil {
			c.JSON(400, gin.H{"error": "cannot rewind uploaded image"})
			return
		}
	} else {
		c.JSON(400, gin.H{"error": "uploaded image cannot be processed"})
		return
	}
	key := storage.Key(id, fmt.Sprintf("%d%s", time.Now().UnixNano(), ext))
	ctx, cancel := context.WithTimeout(c, 30*time.Second)
	defer cancel()
	if err = h.Files.Put(ctx, key, contentType, file, f.Size); err != nil {
		c.JSON(502, gin.H{"error": "object storage upload failed"})
		return
	}
	var imageID int64
	err = h.DB.QueryRow(c, `INSERT INTO product_images(product_id,object_key,content_type) VALUES($1,$2,$3) RETURNING id`, id, key, contentType).Scan(&imageID)
	if err != nil {
		_ = h.Files.Delete(ctx, key)
		c.JSON(500, gin.H{"error": "could not save image metadata"})
		return
	}
	url, urlErr := h.Files.URL(ctx, key)
	if urlErr != nil {
		log.Printf("could not generate image URL: %v", urlErr)
		c.JSON(500, gin.H{"error": "could not generate image URL"})
		return
	}
	c.JSON(201, gin.H{"id": imageID, "url": url})
}
func (h *Handler) DeleteImage(c *gin.Context) {
	pid, e1 := strconv.ParseInt(c.Param("id"), 10, 64)
	iid, e2 := strconv.ParseInt(c.Param("imageID"), 10, 64)
	if e1 != nil || e2 != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	var key string
	err := h.DB.QueryRow(c, `SELECT i.object_key FROM product_images i JOIN products p ON p.id=i.product_id WHERE i.id=$1 AND p.id=$2 AND p.seller_id=$3`, iid, pid, userID(c)).Scan(&key)
	if err != nil {
		c.JSON(404, gin.H{"error": "image not found or not owned by user"})
		return
	}
	// Keep metadata intact if object storage is unavailable. This makes a
	// failed MinIO deletion retryable instead of losing the only object key.
	ctx, cancel := context.WithTimeout(c, 10*time.Second)
	defer cancel()
	if err = h.Files.Delete(ctx, key); err != nil {
		c.JSON(502, gin.H{"error": "object storage deletion failed; image metadata was preserved"})
		return
	}
	if _, err = h.DB.Exec(c, `DELETE FROM product_images WHERE id=$1`, iid); err != nil {
		c.JSON(500, gin.H{"error": "image object deleted but metadata cleanup failed"})
		return
	}
	c.JSON(200, gin.H{"message": "image deleted"})
}
