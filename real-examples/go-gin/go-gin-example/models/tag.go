package models

type Tag struct {
	Model

	Name       string `json:"name"`
	CreatedBy  string `json:"created_by"`
	ModifiedBy string `json:"modified_by"`
	State      int    `json:"state"`
}

var (
	tags      = []Tag{}
	nextTagID = 1
)

func seedTagsLocked() {
	if len(tags) > 0 {
		return
	}
	now := nowUnix()
	tags = []Tag{
		{
			Model:      Model{ID: 1, CreatedOn: now, ModifiedOn: now},
			Name:       "local",
			CreatedBy:  "tester",
			ModifiedBy: "tester",
			State:      1,
		},
	}
	nextTagID = 2
}

func tagMatches(tag Tag, maps interface{}) bool {
	if tag.DeletedOn != 0 {
		return false
	}
	if maps == nil {
		return true
	}
	m, ok := maps.(map[string]interface{})
	if !ok {
		return true
	}
	if v, ok := m["deleted_on"]; ok && tag.DeletedOn != toInt(v) {
		return false
	}
	if v, ok := m["name"]; ok && tag.Name != toString(v) {
		return false
	}
	if v, ok := m["state"]; ok && tag.State != toInt(v) {
		return false
	}
	return true
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func toString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// ExistTagByName checks if there is a tag with the same name
func ExistTagByName(name string) (bool, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	for _, tag := range tags {
		if tag.DeletedOn == 0 && tag.Name == name {
			return true, nil
		}
	}
	return false, nil
}

// AddTag Add a Tag
func AddTag(name string, state int, createdBy string) error {
	storeMu.Lock()
	defer storeMu.Unlock()

	now := nowUnix()
	tags = append(tags, Tag{
		Model:     Model{ID: nextTagID, CreatedOn: now, ModifiedOn: now},
		Name:      name,
		State:     state,
		CreatedBy: createdBy,
	})
	nextTagID++
	return nil
}

// GetTags gets a list of tags based on paging and constraints
func GetTags(pageNum int, pageSize int, maps interface{}) ([]Tag, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	result := make([]Tag, 0)
	for _, tag := range tags {
		if tagMatches(tag, maps) {
			result = append(result, tag)
		}
	}

	if pageSize > 0 {
		if pageNum < 0 {
			pageNum = 0
		}
		if pageNum > len(result) {
			pageNum = len(result)
		}
		end := pageNum + pageSize
		if end > len(result) {
			end = len(result)
		}
		result = result[pageNum:end]
	}

	return result, nil
}

// GetTagTotal counts the total number of tags based on the constraint
func GetTagTotal(maps interface{}) (int, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	count := 0
	for _, tag := range tags {
		if tagMatches(tag, maps) {
			count++
		}
	}
	return count, nil
}

// ExistTagByID determines whether a Tag exists based on the ID
func ExistTagByID(id int) (bool, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	for _, tag := range tags {
		if tag.DeletedOn == 0 && tag.ID == id {
			return true, nil
		}
	}
	return false, nil
}

// DeleteTag delete a tag (soft delete)
func DeleteTag(id int) error {
	storeMu.Lock()
	defer storeMu.Unlock()

	for i := range tags {
		if tags[i].DeletedOn == 0 && tags[i].ID == id {
			tags[i].DeletedOn = nowUnix()
			return nil
		}
	}
	return nil
}

// EditTag modify a single tag
func EditTag(id int, data interface{}) error {
	storeMu.Lock()
	defer storeMu.Unlock()

	updates, _ := data.(map[string]interface{})
	for i := range tags {
		if tags[i].DeletedOn != 0 || tags[i].ID != id {
			continue
		}
		if updates != nil {
			if v, ok := updates["name"]; ok {
				tags[i].Name = toString(v)
			}
			if v, ok := updates["modified_by"]; ok {
				tags[i].ModifiedBy = toString(v)
			}
			if v, ok := updates["state"]; ok {
				tags[i].State = toInt(v)
			}
		}
		tags[i].ModifiedOn = nowUnix()
		return nil
	}
	return nil
}

// CleanAllTag clear all soft-deleted tags
func CleanAllTag() (bool, error) {
	storeMu.Lock()
	defer storeMu.Unlock()

	remaining := tags[:0]
	for _, tag := range tags {
		if tag.DeletedOn == 0 {
			remaining = append(remaining, tag)
		}
	}
	tags = remaining
	return true, nil
}
