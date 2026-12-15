package models

type Article struct {
	Model

	TagID int `json:"tag_id"`
	Tag   Tag `json:"tag"`

	Title         string `json:"title"`
	Desc          string `json:"desc"`
	Content       string `json:"content"`
	CoverImageUrl string `json:"cover_image_url"`
	CreatedBy     string `json:"created_by"`
	ModifiedBy    string `json:"modified_by"`
	State         int    `json:"state"`
}

var (
	articles      = []Article{}
	nextArticleID = 1
)

func seedArticlesLocked() {
	if len(articles) > 0 {
		return
	}
	now := nowUnix()
	articles = []Article{
		{
			Model:         Model{ID: 1, CreatedOn: now, ModifiedOn: now},
			TagID:         1,
			Title:         "Mock Article One",
			Desc:          "local in-memory mock article",
			Content:       "mock content one",
			CoverImageUrl: "",
			CreatedBy:     "tester",
			ModifiedBy:    "tester",
			State:         1,
		},
	}
	nextArticleID = 2
}

func tagByIDLocked(id int) Tag {
	for _, tag := range tags {
		if tag.DeletedOn == 0 && tag.ID == id {
			return tag
		}
	}
	return Tag{}
}

func articleMatches(article Article, maps interface{}) bool {
	if article.DeletedOn != 0 {
		return false
	}
	if maps == nil {
		return true
	}
	m, ok := maps.(map[string]interface{})
	if !ok {
		return true
	}
	if v, ok := m["deleted_on"]; ok && article.DeletedOn != toInt(v) {
		return false
	}
	if v, ok := m["state"]; ok && article.State != toInt(v) {
		return false
	}
	if v, ok := m["tag_id"]; ok && article.TagID != toInt(v) {
		return false
	}
	return true
}

// ExistArticleByID checks if an article exists based on ID
func ExistArticleByID(id int) (bool, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	for _, article := range articles {
		if article.DeletedOn == 0 && article.ID == id {
			return true, nil
		}
	}
	return false, nil
}

// GetArticleTotal gets the total number of articles based on the constraints
func GetArticleTotal(maps interface{}) (int, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	count := 0
	for _, article := range articles {
		if articleMatches(article, maps) {
			count++
		}
	}
	return count, nil
}

// GetArticles gets a list of articles based on paging constraints
func GetArticles(pageNum int, pageSize int, maps interface{}) ([]*Article, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	matched := make([]Article, 0)
	for _, article := range articles {
		if articleMatches(article, maps) {
			matched = append(matched, article)
		}
	}

	if pageSize > 0 {
		if pageNum < 0 {
			pageNum = 0
		}
		if pageNum > len(matched) {
			pageNum = len(matched)
		}
		end := pageNum + pageSize
		if end > len(matched) {
			end = len(matched)
		}
		matched = matched[pageNum:end]
	}

	result := make([]*Article, 0, len(matched))
	for _, article := range matched {
		item := article
		item.Tag = tagByIDLocked(item.TagID)
		result = append(result, &item)
	}
	return result, nil
}

// GetArticle Get a single article based on ID
func GetArticle(id int) (*Article, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	for _, article := range articles {
		if article.DeletedOn != 0 || article.ID != id {
			continue
		}
		item := article
		item.Tag = tagByIDLocked(item.TagID)
		return &item, nil
	}
	return &Article{}, nil
}

// EditArticle modify a single article
func EditArticle(id int, data interface{}) error {
	storeMu.Lock()
	defer storeMu.Unlock()

	updates, _ := data.(map[string]interface{})
	for i := range articles {
		if articles[i].DeletedOn != 0 || articles[i].ID != id {
			continue
		}
		if updates != nil {
			if v, ok := updates["tag_id"]; ok {
				articles[i].TagID = toInt(v)
			}
			if v, ok := updates["title"]; ok {
				articles[i].Title = toString(v)
			}
			if v, ok := updates["desc"]; ok {
				articles[i].Desc = toString(v)
			}
			if v, ok := updates["content"]; ok {
				articles[i].Content = toString(v)
			}
			if v, ok := updates["cover_image_url"]; ok {
				articles[i].CoverImageUrl = toString(v)
			}
			if v, ok := updates["state"]; ok {
				articles[i].State = toInt(v)
			}
			if v, ok := updates["modified_by"]; ok {
				articles[i].ModifiedBy = toString(v)
			}
		}
		articles[i].ModifiedOn = nowUnix()
		return nil
	}
	return nil
}

// AddArticle add a single article
func AddArticle(data map[string]interface{}) error {
	storeMu.Lock()
	defer storeMu.Unlock()

	now := nowUnix()
	article := Article{
		Model:         Model{ID: nextArticleID, CreatedOn: now, ModifiedOn: now},
		TagID:         toInt(data["tag_id"]),
		Title:         toString(data["title"]),
		Desc:          toString(data["desc"]),
		Content:       toString(data["content"]),
		CoverImageUrl: toString(data["cover_image_url"]),
		CreatedBy:     toString(data["created_by"]),
		ModifiedBy:    toString(data["modified_by"]),
		State:         toInt(data["state"]),
	}
	nextArticleID++
	articles = append(articles, article)
	return nil
}

// DeleteArticle delete a single article (soft delete)
func DeleteArticle(id int) error {
	storeMu.Lock()
	defer storeMu.Unlock()

	for i := range articles {
		if articles[i].DeletedOn == 0 && articles[i].ID == id {
			articles[i].DeletedOn = nowUnix()
			return nil
		}
	}
	return nil
}

// CleanAllArticle clear all soft-deleted articles
func CleanAllArticle() error {
	storeMu.Lock()
	defer storeMu.Unlock()

	remaining := articles[:0]
	for _, article := range articles {
		if article.DeletedOn == 0 {
			remaining = append(remaining, article)
		}
	}
	articles = remaining
	return nil
}
