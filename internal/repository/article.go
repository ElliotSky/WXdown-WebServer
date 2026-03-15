package repository

import (
	"time"
	"wxdown-webserver-v3/internal/model"

	"gorm.io/gorm"
)

// ArticleRepository 文章数据访问
type ArticleRepository struct {
	db *gorm.DB
}

// FolderSummary 公众号目录摘要
type FolderSummary struct {
	Folder string `json:"folder"`
	Count  int64  `json:"count"`
}

// NewArticleRepository 创建文章仓库
func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create 创建文章
func (r *ArticleRepository) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

// GetByID 根据ID获取文章（仅限用户自己的）
func (r *ArticleRepository) GetByID(userID, id uint) (*model.Article, error) {
	var article model.Article
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// GetByURL 根据URL获取文章（仅限用户自己的）
func (r *ArticleRepository) GetByURL(userID uint, url string) (*model.Article, error) {
	var article model.Article
	err := r.db.Where("original_url = ? AND user_id = ?", url, userID).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// GetByUserID 获取用户文章列表
func (r *ArticleRepository) GetByUserID(userID uint, page, pageSize int, folder, keyword string, archived bool) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64

	query := r.db.Model(&model.Article{}).Where("user_id = ? AND is_archived = ?", userID, archived)

	// 文件夹过滤
	if folder != "" {
		query = query.Where("folder = ?", folder)
	}

	// 关键词搜索
	if keyword != "" {
		query = query.Where("title LIKE ? OR author LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// Update 更新文章
func (r *ArticleRepository) Update(userID uint, article *model.Article) error {
	return r.db.Where("user_id = ?", userID).Save(article).Error
}

// UpdateArchiveStatus 更新文章归档状态
func (r *ArticleRepository) UpdateArchiveStatus(userID, id uint, archived bool) error {
	updates := map[string]interface{}{
		"is_archived": archived,
	}
	if archived {
		now := time.Now()
		updates["archived_at"] = &now
	} else {
		updates["archived_at"] = nil
	}

	result := r.db.Model(&model.Article{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete 删除文章（仅限用户自己的）
func (r *ArticleRepository) Delete(userID, id uint) error {
	// 先检查文章是否存在且属于该用户
	article, err := r.GetByID(userID, id)
	if err != nil {
		return err
	}
	
	// 使用主键删除（更可靠的方式）
	// GORM的Delete方法：如果传入的模型有主键值，会使用主键删除
	// 这里使用Where条件确保只能删除属于该用户的文章
	result := r.db.Where("user_id = ?", userID).Delete(article)
	if result.Error != nil {
		return result.Error
	}
	
	// 检查是否真的删除了记录
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	
	return nil
}

// HasArticlesInFolder 判断指定用户在某个文件夹下是否还有文章
func (r *ArticleRepository) HasArticlesInFolder(userID uint, folder string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Article{}).
		Where("user_id = ? AND folder = ?", userID, folder).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetFolders 获取用户的文件夹列表
func (r *ArticleRepository) GetFolders(userID uint, archived bool) ([]FolderSummary, error) {
	var folders []FolderSummary
	err := r.db.Model(&model.Article{}).
		Select("folder, COUNT(*) AS count").
		Where("user_id = ? AND folder != '' AND is_archived = ?", userID, archived).
		Group("folder").
		Order("folder ASC").
		Scan(&folders).Error
	return folders, err
}

