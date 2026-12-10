package backlog

type GetNotificationsParams struct {
	MinID *int64 `form:"minId"`
	MaxID *int64 `form:"maxId"`
	Count *int64 `form:"count"`
	Order *Order `form:"order"`
}

type GetNotificationsCountParams struct {
	AlreadyRead         bool `form:"alreadyRead"`
	ResourceAlreadyRead bool `form:"resourceAlreadyRead"`
}

type GetDocumentsParams struct {
	ProjectID []int64 `form:"projectId"`
	Keyword   *string `form:"keyword"`
	Sort      *string `form:"sort"`
	Order     *Order  `form:"order"`
	Offset    int64   `form:"offset"`
	Count     *int64  `form:"count"`
}

type AddDocumentParams struct {
	ProjectID int64   `form:"projectId"`
	Title     *string `form:"title"`
	Content   *string `form:"content"`
	Emoji     *string `form:"emoji"`
	ParentID  *string `form:"parentId"`
	AddLast   *bool   `form:"addLast"`
}

type UpdateDocumentParams struct {
	Title *string `form:"title"`
	Emoji *string `form:"emoji"`
}

type GetActivitiesParams struct {
	ActivityTypeID []ActivityType `form:"activityTypeId"`
	MinID          *int64         `form:"minId"`
	MaxID          *int64         `form:"maxId"`
	Count          *int64         `form:"count"`
	Order          *Order         `form:"order"`
}

type PutSpaceNotificationParams struct {
	Content string `form:"content"`
}

type PostUserParams struct {
	UserID      string   `form:"userId"`
	Password    string   `form:"password"`
	Name        string   `form:"name"`
	MailAddress string   `form:"mailAddress"`
	RoleType    RoleType `form:"roleType"`
}

type PatchUserParams struct {
	Password    *string   `form:"password"`
	Name        *string   `form:"name"`
	MailAddress *string   `form:"mailAddress"`
	RoleType    *RoleType `form:"roleType"`
}

type GetUserActivitiesParams struct {
	ActivityTypeID []ActivityType `form:"activityTypeId"`
	MinID          *int64         `form:"minId"`
	MaxID          *int64         `form:"maxId"`
	Count          *int64         `form:"count"`
	Order          *Order         `form:"order"`
}

type GetUserStarsParams struct {
	MinID *int64 `form:"minId"`
	MaxID *int64 `form:"maxId"`
	Count *int64 `form:"count"`
	Order *Order `form:"order"`
}

type GetUserStarsCountParams struct {
	Since *string `form:"since"`
	Until *string `form:"until"`
}

type GetRecentlyViewedParams struct {
	Order  *Order `form:"order"`
	Offset *int64 `form:"offset"`
	Count  *int64 `form:"count"`
}

type GetWatchingListParams struct {
	Order               *Order  `form:"order"`
	Sort                *string `form:"sort"`
	Count               *int64  `form:"count"`
	Offset              *int64  `form:"offset"`
	ResourceAlreadyRead *bool   `form:"resourceAlreadyRead"`
	IssueID             []int64 `form:"issueId"`
}

type GetWatchingListCountParams struct {
	ResourceAlreadyRead *bool `form:"resourceAlreadyRead"`
	AlreadyRead         *bool `form:"alreadyRead"`
}

type PostWatchingListItemParams struct {
	IssueIDOrKey IDOrKey `form:"issueIdOrKey"`
	Note         string  `form:"note"`
}

type GetTeamsParams struct {
	Order  *Order `form:"order"`
	Offset *int64 `form:"offset"`
	Count  *int64 `form:"count"`
}

type PostTeamParams struct {
	Name    string  `form:"name"`
	Members []int64 `form:"members"`
}

type PatchTeamParams struct {
	Name    *string `form:"name"`
	Members []int64 `form:"members"`
}

type PostProjectParams struct {
	Name                              string             `form:"name"`
	Key                               string             `form:"key"`
	ChartEnabled                      bool               `form:"chartEnabled"`
	ProjectLeaderCanEditProjectLeader *bool              `form:"projectLeaderCanEditProjectLeader"`
	SubtaskingEnabled                 bool               `form:"subtaskingEnabled"`
	GrandchildIssueEnabled            *bool              `form:"grandchildIssueEnabled"`
	TextFormattingRule                TextFormattingRule `form:"textFormattingRule"`
}

type PatchProjectParams struct {
	Name                              *string             `form:"name"`
	Key                               *string             `form:"key"`
	ChartEnabled                      *bool               `form:"chartEnabled"`
	SubtaskingEnabled                 *bool               `form:"subtaskingEnabled"`
	GrandchildIssueEnabled            *bool               `form:"grandchildIssueEnabled"`
	ProjectLeaderCanEditProjectLeader *bool               `form:"projectLeaderCanEditProjectLeader"`
	TextFormattingRule                *TextFormattingRule `form:"textFormattingRule"`
	Archived                          *bool               `form:"archived"`
}

type GetProjectsParams struct {
	Archived *bool `form:"archived"`
	All      *bool `form:"all"`
}

type DeleteProjectUsersParams struct {
	UserID int64 `form:"userId"`
}

type PostProjectAdministratorsParams struct {
	UserID int64 `form:"userId"`
}

type DeleteProjectAdministratorsParams struct {
	UserID int64 `form:"userId"`
}

type PostIssueTypeParams struct {
	Name  string         `form:"name"`
	Color IssueTypeColor `form:"color"`
}

type PatchIssueTypeParams struct {
	Name  *string         `form:"name"`
	Color *IssueTypeColor `form:"color"`
}

type DeleteIssueTypeParams struct {
	SubstituteIssueTypeID int64 `form:"substituteIssueTypeId"`
}

type PostCategoriesParams struct {
	Name string `form:"name"`
}

type PatchCategoriesParams struct {
	Name string `form:"name"`
}

type PostVersionsParams struct {
	Name           string  `form:"name"`
	Description    *string `form:"description"`
	StartDate      *string `form:"startDate"`
	ReleaseDueDate *string `form:"releaseDueDate"`
}

type PatchVersionsParams struct {
	Name           string  `form:"name"`
	Description    *string `form:"description"`
	StartDate      *string `form:"startDate"`
	ReleaseDueDate *string `form:"releaseDueDate"`
	Archived       *bool   `form:"archived"`
}

type PostCustomFieldParams struct {
	TypeID               CustomFieldType `form:"typeId"`
	Name                 string          `form:"name"`
	ApplicableIssueTypes []int64         `form:"applicableIssueTypes"`
	Description          *string         `form:"description"`
	Required             *bool           `form:"required"`
	Min                  any             `form:"min"`
	Max                  any             `form:"max"`
	InitialValue         *float64        `form:"initialValue"`
	Unit                 *string         `form:"unit"`
	InitialValueType     *int64          `form:"initialValueType"`
	InitialDate          *string         `form:"initialDate"`
	InitialShift         *int64          `form:"initialShift"`
	Items                []string        `form:"items"`
	AllowInput           *bool           `form:"allowInput"`
	AllowAddItem         *bool           `form:"allowAddItem"`
}

type PatchCustomFieldParams struct {
	Name                 *string  `form:"name"`
	ApplicableIssueTypes []int64  `form:"applicableIssueTypes"`
	Description          *string  `form:"description"`
	Required             *bool    `form:"required"`
	Min                  any      `form:"min"`
	Max                  any      `form:"max"`
	InitialValue         *float64 `form:"initialValue"`
	Unit                 *string  `form:"unit"`
	InitialValueType     *int64   `form:"initialValueType"`
	InitialDate          *string  `form:"initialDate"`
	InitialShift         *int64   `form:"initialShift"`
	Items                []string `form:"items"`
	AllowInput           *bool    `form:"allowInput"`
	AllowAddItem         *bool    `form:"allowAddItem"`
}

type PostCustomFieldItemParams struct {
	Name string `form:"name"`
}

type PatchCustomFieldItemParams struct {
	Name string `form:"name"`
}

type GetSharedFilesParams struct {
	Order  *Order `form:"order"`
	Offset *int64 `form:"offset"`
	Count  *int64 `form:"count"`
}

type PostWebhookParams struct {
	Name            *string             `form:"name"`
	Description     *string             `form:"description"`
	HookURL         *string             `form:"hookUrl"`
	AllEvent        *bool               `form:"allEvent"`
	ActivityTypeIds []WebhookActivityID `form:"activityTypeIds"`
}

type PatchWebhookParams struct {
	Name            *string `form:"name"`
	Description     *string `form:"description"`
	HookURL         *string `form:"hookUrl"`
	AllEvent        *bool   `form:"allEvent"`
	ActivityTypeIds []int64 `form:"activityTypeIds"`
}

type PostStarParams struct {
	IssueID              *int64 `form:"issueId"`
	CommentID            *int64 `form:"commentId"`
	WikiID               *int64 `form:"wikiId"`
	PullRequestID        *int64 `form:"pullRequestId"`
	PullRequestCommentID *int64 `form:"pullRequestCommentId"`
}

type PostStatusParams struct {
	Name  string             `form:"name"`
	Color ProjectStatusColor `form:"color"`
}

type PatchStatusParams struct {
	Name  *string             `form:"name"`
	Color *ProjectStatusColor `form:"color"`
}

type PostIssueParams struct {
	ProjectID      int64    `form:"projectId"`
	Summary        string   `form:"summary"`
	PriorityID     int64    `form:"priorityId"`
	IssueTypeID    int64    `form:"issueTypeId"`
	ParentIssueID  *int64   `form:"parentIssueId"`
	Description    *string  `form:"description"`
	StartDate      *string  `form:"startDate"`
	DueDate        *string  `form:"dueDate"`
	EstimatedHours *float64 `form:"estimatedHours"`
	ActualHours    *float64 `form:"actualHours"`
	CategoryID     []int64  `form:"categoryId"`
	VersionID      []int64  `form:"versionId"`
	MilestoneID    []int64  `form:"milestoneId"`
	AssigneeID     *int64   `form:"assigneeId"`
	NotifiedUserID []int64  `form:"notifiedUserId"`
	AttachmentID   []int64  `form:"attachmentId"`
	CustomFields   Params   `form:"*"`
}

type PatchIssueParams struct {
	Summary        *string  `form:"summary"`
	ParentIssueID  *int64   `form:"parentIssueId"`
	Description    *string  `form:"description"`
	StatusID       *int64   `form:"statusId"`
	ResolutionID   *int64   `form:"resolutionId"`
	StartDate      *string  `form:"startDate"`
	DueDate        *string  `form:"dueDate"`
	EstimatedHours *float64 `form:"estimatedHours"`
	ActualHours    *float64 `form:"actualHours"`
	IssueTypeID    *int64   `form:"issueTypeId"`
	CategoryID     []int64  `form:"categoryId"`
	VersionID      []int64  `form:"versionId"`
	MilestoneID    []int64  `form:"milestoneId"`
	PriorityID     *int64   `form:"priorityId"`
	AssigneeID     *int64   `form:"assigneeId"`
	NotifiedUserID []int64  `form:"notifiedUserId"`
	AttachmentID   []int64  `form:"attachmentId"`
	Comment        *string  `form:"comment"`
	CustomFields   Params   `form:"*"`
}

type GetIssuesParams struct {
	ProjectID      []int64          `form:"projectId"`
	IssueTypeID    []int64          `form:"issueTypeId"`
	CategoryID     []int64          `form:"categoryId"`
	VersionID      []int64          `form:"versionId"`
	MilestoneID    []int64          `form:"milestoneId"`
	StatusID       []int64          `form:"statusId"`
	PriorityID     []int64          `form:"priorityId"`
	AssigneeID     []int64          `form:"assigneeId"`
	CreatedUserID  []int64          `form:"createdUserId"`
	ResolutionID   []int64          `form:"resolutionId"`
	ParentChild    *ParentChildType `form:"parentChild"`
	Attachment     *bool            `form:"attachment"`
	SharedFile     *bool            `form:"sharedFile"`
	Sort           *SortKey         `form:"sort"`
	Order          *Order           `form:"order"`
	Offset         *int64           `form:"offset"`
	Count          *int64           `form:"count"`
	Expand         []IssueExpand    `form:"expand"`
	CreatedSince   *string          `form:"createdSince"`
	CreatedUntil   *string          `form:"createdUntil"`
	UpdatedSince   *string          `form:"updatedSince"`
	UpdatedUntil   *string          `form:"updatedUntil"`
	StartDateSince *string          `form:"startDateSince"`
	StartDateUntil *string          `form:"startDateUntil"`
	DueDateSince   *string          `form:"dueDateSince"`
	DueDateUntil   *string          `form:"dueDateUntil"`
	HasDueDate     *bool            `form:"hasDueDate"`
	ID             []int64          `form:"id"`
	ParentIssueID  []int64          `form:"parentIssueId"`
	Keyword        *string          `form:"keyword"`
	CustomFields   Params           `form:"*"`
}

type GetIssueParams struct {
	Expand []IssueExpand `form:"expand"`
}

type GetIssueCommentsParams struct {
	MinID *int64 `form:"minId"`
	MaxID *int64 `form:"maxId"`
	Count *int64 `form:"count"`
	Order *Order `form:"order"`
}

type PostIssueCommentsParams struct {
	Content        string  `form:"content"`
	NotifiedUserID []int64 `form:"notifiedUserId"`
	AttachmentID   []int64 `form:"attachmentId"`
}

type PatchIssueCommentParams struct {
	Content string `form:"content"`
}

type IssueCommentNotifications struct {
	NotifiedUserID []int64 `form:"notifiedUserId"`
}

type LinkIssueSharedFilesParams struct {
	FileID []int64 `form:"fileId"`
}

type AddRelatedIssueParams struct {
	TargetIssueID int64 `form:"targetIssueId"`
}

type GetPullRequestsParams struct {
	StatusID      []int64 `form:"statusId"`
	AssigneeID    []int64 `form:"assigneeId"`
	IssueID       []int64 `form:"issueId"`
	CreatedUserID []int64 `form:"createdUserId"`
	Offset        *int64  `form:"offset"`
	Count         *int64  `form:"count"`
}

type PostPullRequestParams struct {
	Summary        string  `form:"summary"`
	Description    string  `form:"description"`
	Base           string  `form:"base"`
	Branch         string  `form:"branch"`
	IssueID        *int64  `form:"issueId"`
	AssigneeID     *int64  `form:"assigneeId"`
	NotifiedUserID []int64 `form:"notifiedUserId"`
	AttachmentID   []int64 `form:"attachmentId"`
}

type PatchPullRequestParams struct {
	Summary        *string  `form:"summary"`
	Description    *string  `form:"description"`
	IssueID        *int64   `form:"issueId"`
	AssigneeID     *int64   `form:"assigneeId"`
	NotifiedUserID []int64  `form:"notifiedUserId"`
	Comment        []string `form:"comment"`
}

type GetPullRequestCommentsParams struct {
	MinID *int64 `form:"minId"`
	MaxID *int64 `form:"maxId"`
	Count *int64 `form:"count"`
	Order *Order `form:"order"`
}

type PostPullRequestCommentsParams struct {
	Content        string  `form:"content"`
	NotifiedUserID []int64 `form:"notifiedUserId"`
}

type PatchPullRequestCommentsParams struct {
	Content string `form:"content"`
}

type GetWikisParams struct {
	ProjectIDOrKey IDOrKey `form:"projectIdOrKey"`
	Keyword        *string `form:"keyword"`
}

type PostWikiParams struct {
	ProjectID  int64  `form:"projectId"`
	Name       string `form:"name"`
	Content    string `form:"content"`
	MailNotify *bool  `form:"mailNotify"`
}

type PatchWikiParams struct {
	Name       *string `form:"name"`
	Content    *string `form:"content"`
	MailNotify *bool   `form:"mailNotify"`
}

type GetWikisHistoryParams struct {
	MinID *int64 `form:"minId"`
	MaxID *int64 `form:"maxId"`
	Count *int64 `form:"count"`
	Order *Order `form:"order"`
}
