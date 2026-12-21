package dictionaries

type LevelDictionary struct{}
type RoleDictionary struct{}
type StatusPostDictionary struct{}
type StatusReactionDictionary struct{}
type StatusWordDictionary struct{}

const (
	BEGINNER          = 1
	ELEMENTARY        = 2
	INTERMEDIATE      = 3
	UPPERINTERMEDIATE = 4
	ADVANCED          = 5
	PROFICIENCY       = 6
)

const (
	WAITING  = 1
	APPROVED = 2
	REJECTED = 3
)

const (
	LIKE    = 1
	DISLIKE = 2
)

const (
	ROLEUSER  = 1
	ROLEADMIN = 2
)

const (
	NONE     = 1
	LEARNING = 2
	LEARNED  = 3
)

func (r StatusWordDictionary) GetList() map[int]string {
	return map[int]string{
		NONE:     "Не выучено",
		LEARNING: "В процессе обучения",
		LEARNED:  "Изучено",
	}
}
func (r StatusWordDictionary) Get(index int) string {
	name, _ := r.GetList()[index]
	return name
}

func (r RoleDictionary) GetList() map[int]string {
	return map[int]string{
		ROLEUSER:  "Пользователь",
		ROLEADMIN: "Администратор",
	}
}
func (r RoleDictionary) Get(index int) string {
	name, _ := r.GetList()[index]
	return name
}

func (r StatusReactionDictionary) GetList() map[int]string {
	return map[int]string{
		LIKE:    "Лайк",
		DISLIKE: "Дизлайк",
	}
}
func (r StatusReactionDictionary) Get(index int) string {
	name, _ := r.GetList()[index]
	return name
}

func (r LevelDictionary) GetList() map[int]string {
	return map[int]string{
		BEGINNER:          "Начальный",
		ELEMENTARY:        "Базовый",
		INTERMEDIATE:      "Средний",
		UPPERINTERMEDIATE: "Выше среднего",
		ADVANCED:          "Продвинутый",
		PROFICIENCY:       "Профессиональный",
	}
}
func (r LevelDictionary) Get(index int) string {
	name, _ := r.GetList()[index]
	return name
}

func (r StatusPostDictionary) GetList() map[int]string {
	return map[int]string{
		WAITING:  "В ожидании рассмотрения",
		APPROVED: "Одобрено к публикации",
		REJECTED: "Отказано в публикации",
	}
}
func (r StatusPostDictionary) Get(index int) string {
	name, _ := r.GetList()[index]
	return name
}
