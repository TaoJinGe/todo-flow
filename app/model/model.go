// Package model 定义 Todo Flow 的领域数据结构。
// 所有结构体均为 Wails 绑定与 API 传输共用，字段使用 JSON 标签。
package model

// Priority 优先级取值，与滴答清单习惯保持一致的 0/1/3/5。
const (
	PriorityNone   = 0
	PriorityLow    = 1
	PriorityMedium = 3
	PriorityHigh   = 5
)

// 任务状态。
const (
	StatusTodo = "todo"
	StatusDone = "done"
)

// 视图模式。
const (
	ViewList     = "list"
	ViewBoard    = "board"
	ViewCalendar = "calendar"
	ViewQuadrant = "quadrant"
)

// 内置清单 ID。收集箱是真实存储清单，其余为虚拟视图，由查询计算。
const (
	ListInbox    = "inbox"
	VirtualToday = "view_today"
)

// Task 是任务主记录。Subtask 通过 ParentID 指向父任务，支持多级。
type Task struct {
	ID          string  `json:"id"`
	ListID      string  `json:"listId"`
	SectionID   string  `json:"sectionId"`
	ParentID    string  `json:"parentId"`
	Title       string  `json:"title"`
	Notes       string  `json:"notes"`
	Status      string  `json:"status"`
	Priority    int     `json:"priority"`
	DueDate     string  `json:"dueDate"`
	DueTime     string  `json:"dueTime"`
	AllDay      bool    `json:"allDay"`
	StartDate   string  `json:"startDate"`
	StartTime   string  `json:"startTime"`
	RepeatRule  string  `json:"repeatRule"`
	RepeatUntil string  `json:"repeatUntil"`
	CompletedAt string  `json:"completedAt"`
	SortOrder   float64 `json:"sortOrder"`
	Pinned      bool    `json:"pinned"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	DeletedAt   string  `json:"deletedAt"`
	Version     int64   `json:"version"`

	// 关联数据，仅在任务列表或详情中按需填充。
	TagIDs       []string `json:"tagIds"`
	Tags         []Tag    `json:"tags"`
	SubtaskTotal int      `json:"subtaskTotal"`
	SubtaskDone  int      `json:"subtaskDone"`
	// 四象限显式覆盖值：0 表示按规则推导。
	QuadrantOverride int `json:"quadrantOverride"`
}

// TaskDetail 是任务详情聚合，包含子任务、提醒与附件。
type TaskDetail struct {
	Task        Task         `json:"task"`
	Subtasks    []Task       `json:"subtasks"`
	Reminders   []Reminder   `json:"reminders"`
	Attachments []Attachment `json:"attachments"`
}

// TaskInput 用于创建与更新任务。指针字段表示“未提交则不修改”。
type TaskInput struct {
	ID               string    `json:"id"`
	ListID           *string   `json:"listId"`
	ParentID         *string   `json:"parentId"`
	Title            *string   `json:"title"`
	Notes            *string   `json:"notes"`
	Status           *string   `json:"status"`
	Priority         *int      `json:"priority"`
	DueDate          *string   `json:"dueDate"`
	DueTime          *string   `json:"dueTime"`
	AllDay           *bool     `json:"allDay"`
	StartDate        *string   `json:"startDate"`
	StartTime        *string   `json:"startTime"`
	RepeatRule       *string   `json:"repeatRule"`
	RepeatUntil      *string   `json:"repeatUntil"`
	SortOrder        *float64  `json:"sortOrder"`
	Pinned           *bool     `json:"pinned"`
	TagIDs           *[]string `json:"tagIds"`
	QuadrantOverride *int      `json:"quadrantOverride"`
	SectionID        *string   `json:"sectionId"`
}

// TaskQuery 是视图与筛选查询参数。
type TaskQuery struct {
	View             string   `json:"view"`
	ListID           string   `json:"listId"`
	Keyword          string   `json:"keyword"`
	TagIDs           []string `json:"tagIds"`
	Priorities       []int    `json:"priorities"`
	DateFrom         string   `json:"dateFrom"`
	DateTo           string   `json:"dateTo"`
	IncludeCompleted bool     `json:"includeCompleted"`
	CompletedOnly    bool     `json:"completedOnly"`
	Trash            bool     `json:"trash"`
	SortBy           string   `json:"sortBy"`
	SortDesc         bool     `json:"sortDesc"`
	GroupBy          string   `json:"groupBy"`
	Limit            int      `json:"limit"`
	Offset           int      `json:"offset"`
	IncludeSubtasks  bool     `json:"includeSubtasks"`
}

// TaskGroup 是分组结果，用于看板列与分组列表。
type TaskGroup struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Tasks []Task `json:"tasks"`
	Count int    `json:"count"`
}

// List 是清单或清单文件夹（由 Kind 区分）。
type List struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Color     string  `json:"color"`
	Icon      string  `json:"icon"`
	Kind      string  `json:"kind"` // list | folder
	FolderID  string  `json:"folderId"`
	SortOrder float64 `json:"sortOrder"`
	ViewMode  string  `json:"viewMode"`
	SortBy    string  `json:"sortBy"`
	GroupBy   string  `json:"groupBy"`
	Archived  bool    `json:"archived"`
	RuleJSON  string  `json:"ruleJson"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
	DeletedAt string  `json:"deletedAt"`
	Version   int64   `json:"version"`
	Count     int     `json:"count"`
}

// ListInput 创建或更新清单/文件夹。
type ListInput struct {
	ID        string   `json:"id"`
	Name      *string  `json:"name"`
	Color     *string  `json:"color"`
	Icon      *string  `json:"icon"`
	Kind      *string  `json:"kind"`
	FolderID  *string  `json:"folderId"`
	SortOrder *float64 `json:"sortOrder"`
	ViewMode  *string  `json:"viewMode"`
	SortBy    *string  `json:"sortBy"`
	GroupBy   *string  `json:"groupBy"`
	Archived  *bool    `json:"archived"`
	RuleJSON  *string  `json:"ruleJson"`
}

// Tag 标签。
type Tag struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	DeletedAt string `json:"deletedAt"`
	Version   int64  `json:"version"`
	Count     int    `json:"count"`
}

// TagInput 创建或更新标签。
type TagInput struct {
	ID    string  `json:"id"`
	Name  *string `json:"name"`
	Color *string `json:"color"`
}

// Reminder 提醒，一个任务可有多条。
type Reminder struct {
	ID            string `json:"id"`
	TaskID        string `json:"taskId"`
	RemindAt      string `json:"remindAt"`
	OffsetMinutes int    `json:"offsetMinutes"`
	Sent          bool   `json:"sent"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	DeletedAt     string `json:"deletedAt"`
	Version       int64  `json:"version"`
}

// Attachment 附件元数据，文件本体存放在附件目录。
type Attachment struct {
	ID        string `json:"id"`
	TaskID    string `json:"taskId"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Mime      string `json:"mime"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	DeletedAt string `json:"deletedAt"`
	Version   int64  `json:"version"`
}

// TaskSection 是清单内的自定义任务分组（看板列/列表分组）。
type TaskSection struct {
	ID        string  `json:"id"`
	ListID    string  `json:"listId"`
	Name      string  `json:"name"`
	SortOrder float64 `json:"sortOrder"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
	DeletedAt string  `json:"deletedAt"`
	Version   int64   `json:"version"`
}
