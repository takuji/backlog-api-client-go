package backlog

import "encoding/json"

type FileInfo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type IssueFileInfo struct {
	FileInfo
	CreatedUser User   `json:"createdUser"`
	Created     string `json:"created"`
}

type WikiFileInfo struct {
	FileInfo
	CreatedUser User   `json:"createdUser"`
	Created     string `json:"created"`
}

type PullRequestFileInfo struct {
	FileInfo
	CreatedUser User   `json:"createdUser"`
	Created     string `json:"created"`
}

type DocumentFileInfo struct {
	FileInfo
	CreatedUser User   `json:"createdUser"`
	Created     string `json:"created"`
}

type AccessToken struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

type Space struct {
	SpaceKey           string             `json:"spaceKey"`
	Name               string             `json:"name"`
	OwnerID            int64              `json:"ownerId"`
	Lang               string             `json:"lang"`
	Timezone           string             `json:"timezone"`
	ReportSendTime     string             `json:"reportSendTime"`
	TextFormattingRule TextFormattingRule `json:"textFormattingRule"`
	Created            string             `json:"created"`
	Updated            string             `json:"updated"`
}

type SpaceNotification struct {
	Content string `json:"content"`
	Updated string `json:"updated"`
}

type Project struct {
	ID                                int64              `json:"id"`
	ProjectKey                        string             `json:"projectKey"`
	Name                              string             `json:"name"`
	ChartEnabled                      bool               `json:"chartEnabled"`
	UseResolvedForChart               bool               `json:"useResolvedForChart"`
	SubtaskingEnabled                 bool               `json:"subtaskingEnabled"`
	ProjectLeaderCanEditProjectLeader bool               `json:"projectLeaderCanEditProjectLeader"`
	UseWiki                           bool               `json:"useWiki"`
	UseFileSharing                    bool               `json:"useFileSharing"`
	UseWikiTreeView                   bool               `json:"useWikiTreeView"`
	UseOriginalImageSizeAtWiki        bool               `json:"useOriginalImageSizeAtWiki"`
	UseSubversion                     bool               `json:"useSubversion"`
	UseGit                            bool               `json:"useGit"`
	TextFormattingRule                TextFormattingRule `json:"textFormattingRule"`
	Archived                          bool               `json:"archived"`
	DisplayOrder                      int64              `json:"displayOrder"`
	UseDevAttributes                  bool               `json:"useDevAttributes"`
	GrandchildIssueEnabled            *bool              `json:"grandchildIssueEnabled,omitempty"`
}

type RecentlyViewedProject struct {
	Project Project `json:"project"`
	Updated string  `json:"updated"`
}

type ProjectStatus struct {
	ID           int64              `json:"id"`
	ProjectID    int64              `json:"projectId"`
	Name         string             `json:"name"`
	Color        ProjectStatusColor `json:"color"`
	DisplayOrder int64              `json:"displayOrder"`
}

type Category struct {
	ID           int64  `json:"id"`
	ProjectID    int64  `json:"projectId"`
	Name         string `json:"name"`
	DisplayOrder int64  `json:"displayOrder"`
}

type Version struct {
	ID             int64   `json:"id"`
	ProjectID      int64   `json:"projectId"`
	Name           string  `json:"name"`
	Description    *string `json:"description,omitempty"`
	StartDate      *string `json:"startDate,omitempty"`
	ReleaseDueDate *string `json:"releaseDueDate,omitempty"`
	Archived       bool    `json:"archived"`
	DisplayOrder   int64   `json:"displayOrder"`
}

type CustomFieldItem struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	DisplayOrder int64  `json:"displayOrder"`
}

type CustomFieldInitialDate struct {
	ID    int64   `json:"id"`
	Shift *int64  `json:"shift,omitempty"`
	Date  *string `json:"date,omitempty"`
}

type CustomField struct {
	ID                   int64                   `json:"id"`
	ProjectID            int64                   `json:"projectId"`
	TypeID               CustomFieldType         `json:"typeId"`
	Name                 string                  `json:"name"`
	Description          string                  `json:"description"`
	Required             bool                    `json:"required"`
	UseIssueType         bool                    `json:"useIssueType"`
	ApplicableIssueTypes []int64                 `json:"applicableIssueTypes"`
	DisplayOrder         int64                   `json:"displayOrder"`
	Version              int64                   `json:"version"`
	Min                  json.RawMessage         `json:"min,omitempty"`
	Max                  json.RawMessage         `json:"max,omitempty"`
	InitialValue         *float64                `json:"initialValue,omitempty"`
	Unit                 *string                 `json:"unit,omitempty"`
	InitialDate          *CustomFieldInitialDate `json:"initialDate,omitempty"`
	Items                []CustomFieldItem       `json:"items,omitempty"`
	AllowAddItem         *bool                   `json:"allowAddItem,omitempty"`
	AllowInput           *bool                   `json:"allowInput,omitempty"`
}

type SharedFile struct {
	ID          int64  `json:"id"`
	ProjectID   int64  `json:"projectId"`
	Type        string `json:"type"`
	Dir         string `json:"dir"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	CreatedUser User   `json:"createdUser"`
	Created     string `json:"created"`
	UpdatedUser User   `json:"updatedUser"`
	Updated     string `json:"updated"`
}

type User struct {
	ID            int64     `json:"id"`
	UserID        string    `json:"userId"`
	Name          string    `json:"name"`
	RoleType      RoleType  `json:"roleType"`
	Lang          *Language `json:"lang"`
	MailAddress   string    `json:"mailAddress"`
	LastLoginTime string    `json:"lastLoginTime"`
}

type ActivityChange struct {
	Field     string `json:"field"`
	FieldText string `json:"field_text"`
	NewValue  string `json:"new_value"`
	OldValue  string `json:"old_value"`
	Type      string `json:"type"`
}

type ActivityAttachment struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type ActivitySharedFile struct {
	ID   int64  `json:"id"`
	Dir  string `json:"dir"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type ActivityExternalFileLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type ActivityComment struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
}

type IssueCreatedContent struct {
	ID          int64  `json:"id"`
	KeyID       int64  `json:"key_id"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
}

type IssueContent struct {
	ID                int64                      `json:"id"`
	KeyID             int64                      `json:"key_id"`
	Summary           string                     `json:"summary"`
	Description       string                     `json:"description"`
	Comment           ActivityComment            `json:"comment"`
	Changes           []ActivityChange           `json:"changes"`
	Attachments       []ActivityAttachment       `json:"attachments"`
	SharedFiles       []ActivitySharedFile       `json:"shared_files"`
	ExternalFileLinks []ActivityExternalFileLink `json:"external_file_links"`
}

type IssueDeletedContent struct {
	ID    int64 `json:"id"`
	KeyID int64 `json:"key_id"`
}

type MultiUpdateLink struct {
	ID      int64           `json:"id"`
	KeyID   int64           `json:"key_id"`
	Title   string          `json:"title"`
	Comment ActivityComment `json:"comment"`
}

type MultiUpdateChange struct {
	Field    string `json:"field"`
	NewValue string `json:"new_value"`
	Type     string `json:"type"`
}

type IssueMultiUpdateContent struct {
	TXID    int64 `json:"tx_id"`
	Comment struct {
		Content string `json:"content"`
	} `json:"comment"`
	Link    []MultiUpdateLink   `json:"link"`
	Changes []MultiUpdateChange `json:"changes"`
}

type IssueMultiCreatedLink struct {
	ID    int64  `json:"id"`
	KeyID int64  `json:"key_id"`
	Title string `json:"title"`
}

type IssueMultiCreatedContent struct {
	Link []IssueMultiCreatedLink `json:"link"`
}

type WikiAttachment struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type WikiContent struct {
	ID          int64                `json:"id"`
	Name        string               `json:"name"`
	Content     string               `json:"content"`
	Diff        string               `json:"diff"`
	Version     int64                `json:"version"`
	Attachments []WikiAttachment     `json:"attachments"`
	SharedFiles []ActivitySharedFile `json:"shared_files"`
}

type FileContent struct {
	ID   int64  `json:"id"`
	Dir  string `json:"dir"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type SVNContent struct {
	Rev     string `json:"rev"`
	Comment string `json:"comment"`
}

type GitRevision struct {
	Rev     string `json:"rev"`
	Comment string `json:"comment"`
}

type ActivityGitRepository struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type GitPushedContent struct {
	Repository    ActivityGitRepository `json:"repository"`
	ChangeType    string                `json:"change_type"`
	RevisionType  string                `json:"revision_type"`
	Ref           string                `json:"ref"`
	RevisionCount int64                 `json:"revision_count"`
	Revisions     []GitRevision         `json:"revisions"`
}

type GitRepositoryCreatedContent struct {
	Repository ActivityGitRepository `json:"repository"`
}

type ProjectMemberUpdatedContent struct {
	Users                  []User `json:"users"`
	GroupProjectActivities []struct {
		ID   int64 `json:"id"`
		Type int64 `json:"type"`
	} `json:"group_project_activities"`
	Comment string `json:"comment"`
}

type PullRequestChange struct {
	Field    string `json:"field"`
	NewValue string `json:"new_value"`
	OldValue string `json:"old_value"`
}

type PullRequestIssue struct {
	ID          int64   `json:"id"`
	KeyID       int64   `json:"key_id"`
	IssueKey    *string `json:"issue_key,omitempty"`
	Summary     string  `json:"summary"`
	Description string  `json:"description"`
}

type PullRequestContent struct {
	ID          int64                 `json:"id"`
	Number      int64                 `json:"number"`
	Summary     string                `json:"summary"`
	Description string                `json:"description"`
	Comment     *ActivityComment      `json:"comment"`
	Changes     []PullRequestChange   `json:"changes"`
	Issue       *PullRequestIssue     `json:"issue"`
	Repository  ActivityGitRepository `json:"repository"`
}

type VersionContent struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	StartDate     string `json:"start_date"`
	ReferenceDate string `json:"reference_date"`
	Description   string `json:"description"`
}

type VersionChange struct {
	Field    string `json:"field"`
	NewValue string `json:"new_value"`
	OldValue string `json:"old_value"`
}

type VersionUpdatedContent struct {
	ID      int64           `json:"id"`
	Name    string          `json:"name"`
	Changes []VersionChange `json:"changes"`
}

type TeamSnapshot struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ProjectTeamContent struct {
	Parties []TeamSnapshot `json:"parties"`
}

type StatusDeletedContent struct {
	DeletedStatus struct {
		Name string `json:"name"`
	} `json:"deletedStatus"`
	Link   []IssueMultiCreatedLink `json:"link"`
	Change *MultiUpdateChange      `json:"change"`
}

type DocumentContent struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type DocumentMultiContent struct {
	Documents []DocumentContent `json:"documents"`
}

type Activity struct {
	ID            int64             `json:"id"`
	Project       Project           `json:"project"`
	Type          ActivityType      `json:"type"`
	Content       ActivityContent   `json:"content"`
	Notifications []json.RawMessage `json:"notifications"`
	CreatedUser   User              `json:"createdUser"`
	Created       string            `json:"created"`
}

type DiskUsage struct {
	Issue      int64 `json:"issue"`
	Wiki       int64 `json:"wiki"`
	File       int64 `json:"file"`
	Subversion int64 `json:"subversion"`
	Git        int64 `json:"git"`
	GitLFS     int64 `json:"gitLFS"`
}

type ProjectDiskUsage struct {
	DiskUsage
	ProjectID int64 `json:"projectId"`
}

type SpaceDiskUsage struct {
	DiskUsage
	Capacity int64              `json:"capacity"`
	Details  []ProjectDiskUsage `json:"details"`
}

type CommentNotification struct {
	ID                  int64 `json:"id"`
	AlreadyRead         bool  `json:"alreadyRead"`
	Reason              int64 `json:"reason"`
	User                User  `json:"user"`
	ResourceAlreadyRead bool  `json:"resourceAlreadyRead"`
}

type Document struct {
	ID               string             `json:"id"`
	ProjectID        int64              `json:"projectId"`
	Title            string             `json:"title"`
	Plain            string             `json:"plain"`
	JSON             string             `json:"json"`
	StatusID         int64              `json:"statusId"`
	Emoji            *string            `json:"emoji"`
	Attachments      []DocumentFileInfo `json:"attachments"`
	Tags             []DocumentTag      `json:"tags"`
	CreatedUser      User               `json:"createdUser"`
	Created          string             `json:"created"`
	UpdatedUser      User               `json:"updatedUser"`
	Updated          string             `json:"updated"`
	ChildDocumentIds []string           `json:"childDocumentIds"`
}

type UpdatedDocument struct {
	ID            string                     `json:"id"`
	ProjectID     int64                      `json:"projectId"`
	Title         string                     `json:"title"`
	JSON          map[string]json.RawMessage `json:"json"`
	Plain         *string                    `json:"plain"`
	StatusID      int64                      `json:"statusId"`
	Emoji         *string                    `json:"emoji"`
	CreatedUserID *int64                     `json:"createdUserId"`
	Created       string                     `json:"created"`
	UpdatedUserID *int64                     `json:"updatedUserId"`
	Updated       string                     `json:"updated"`
}

type UpdateDocumentContentResponse struct {
	UpdatedDocument
	Code               *string `json:"code"`
	MarkdownIsFallback bool    `json:"markdownIsFallback"`
}

type DocumentComment struct {
	ID            string                 `json:"id"`
	DocumentID    string                 `json:"documentId"`
	StatusID      int64                  `json:"statusId"`
	Content       string                 `json:"content"`
	Plain         string                 `json:"plain"`
	CommentType   string                 `json:"commentType"`
	CreatedUserID int64                  `json:"createdUserId"`
	Created       string                 `json:"created"`
	UpdatedUserID int64                  `json:"updatedUserId"`
	Updated       string                 `json:"updated"`
	CreatedUser   User                   `json:"createdUser"`
	Replies       []DocumentCommentReply `json:"replies"`
}

type DocumentCommentReply struct {
	ID            string `json:"id"`
	DocumentID    string `json:"documentId"`
	CommentID     string `json:"commentId"`
	Content       string `json:"content"`
	Plain         string `json:"plain"`
	CreatedUserID int64  `json:"createdUserId"`
	Created       string `json:"created"`
	UpdatedUserID int64  `json:"updatedUserId"`
	Updated       string `json:"updated"`
	CreatedUser   User   `json:"createdUser"`
}

type DocumentTag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ActiveTrashTree struct {
	ID       string             `json:"id"`
	Children []DocumentTreeNode `json:"children"`
}

type DocumentTreeNode struct {
	ID        string             `json:"id"`
	Name      *string            `json:"name,omitempty"`
	Children  []DocumentTreeNode `json:"children"`
	StatusID  *int64             `json:"statusId,omitempty"`
	Emoji     *string            `json:"emoji,omitempty"`
	EmojiType *string            `json:"emojiType,omitempty"`
	Updated   *string            `json:"updated,omitempty"`
}

type DocumentTree struct {
	ProjectID  int64            `json:"projectId"`
	ActiveTree *ActiveTrashTree `json:"activeTree,omitempty"`
	TrashTree  *ActiveTrashTree `json:"trashTree,omitempty"`
}

type CustomFieldValueItem struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	DisplayOrder int64  `json:"displayOrder"`
}

type TextCustomFieldValue struct {
	ID          int64           `json:"id"`
	FieldTypeID CustomFieldType `json:"fieldTypeId"`
	Name        string          `json:"name"`
	Value       *string         `json:"value"`
}

type NumericCustomFieldValue struct {
	ID          int64           `json:"id"`
	FieldTypeID CustomFieldType `json:"fieldTypeId"`
	Name        string          `json:"name"`
	Value       *float64        `json:"value"`
}

type DateCustomFieldValue struct {
	ID          int64           `json:"id"`
	FieldTypeID CustomFieldType `json:"fieldTypeId"`
	Name        string          `json:"name"`
	Value       *string         `json:"value"`
}

type SingleListCustomFieldValue struct {
	ID          int64                 `json:"id"`
	FieldTypeID CustomFieldType       `json:"fieldTypeId"`
	Name        string                `json:"name"`
	Value       *CustomFieldValueItem `json:"value"`
}

type MultipleListCustomFieldValue struct {
	ID          int64                  `json:"id"`
	FieldTypeID CustomFieldType        `json:"fieldTypeId"`
	Name        string                 `json:"name"`
	Value       []CustomFieldValueItem `json:"value"`
}

type CheckBoxCustomFieldValue struct {
	ID          int64                  `json:"id"`
	FieldTypeID CustomFieldType        `json:"fieldTypeId"`
	Name        string                 `json:"name"`
	Value       []CustomFieldValueItem `json:"value"`
	OtherValue  *string                `json:"otherValue"`
}

type RadioCustomFieldValue struct {
	ID          int64                 `json:"id"`
	FieldTypeID CustomFieldType       `json:"fieldTypeId"`
	Name        string                `json:"name"`
	Value       *CustomFieldValueItem `json:"value"`
	OtherValue  *string               `json:"otherValue"`
}

type IssueType struct {
	ID                  int64          `json:"id"`
	ProjectID           int64          `json:"projectId"`
	Name                string         `json:"name"`
	Color               IssueTypeColor `json:"color"`
	DisplayOrder        int64          `json:"displayOrder"`
	TemplateSummary     *string        `json:"templateSummary,omitempty"`
	TemplateDescription *string        `json:"templateDescription,omitempty"`
}

type Priority struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Resolution struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Issue struct {
	ID                int64              `json:"id"`
	ProjectID         int64              `json:"projectId"`
	IssueKey          string             `json:"issueKey"`
	KeyID             int64              `json:"keyId"`
	IssueType         IssueType          `json:"issueType"`
	Summary           string             `json:"summary"`
	Description       string             `json:"description"`
	Resolution        *Resolution        `json:"resolution,omitempty"`
	Priority          Priority           `json:"priority"`
	Status            ProjectStatus      `json:"status"`
	Assignee          *User              `json:"assignee,omitempty"`
	Category          []Category         `json:"category"`
	Versions          []Version          `json:"versions"`
	Milestone         []Version          `json:"milestone"`
	StartDate         *string            `json:"startDate,omitempty"`
	DueDate           *string            `json:"dueDate,omitempty"`
	EstimatedHours    *float64           `json:"estimatedHours,omitempty"`
	ActualHours       *float64           `json:"actualHours,omitempty"`
	ParentIssueID     *int64             `json:"parentIssueId,omitempty"`
	CreatedUser       User               `json:"createdUser"`
	Created           string             `json:"created"`
	UpdatedUser       User               `json:"updatedUser"`
	Updated           string             `json:"updated"`
	CustomFields      []CustomFieldValue `json:"customFields"`
	Attachments       []IssueFileInfo    `json:"attachments"`
	SharedFiles       []SharedFile       `json:"sharedFiles"`
	Stars             []Star             `json:"stars"`
	ChildIssueSummary *ChildIssueSummary `json:"childIssueSummary,omitempty"`
}

type RelatedIssue struct {
	Issue
	Type IssueRelationType `json:"type"`
}

type ChildIssueSummary struct {
	Total  int64 `json:"total"`
	Closed int64 `json:"closed"`
}

type RecentlyViewedIssue struct {
	Issue   Issue  `json:"issue"`
	Updated string `json:"updated"`
}

type IssueCount struct {
	Count int64 `json:"count"`
}

type IssueCommentCount struct {
	Count int64 `json:"count"`
}

type IssueComment struct {
	ID            int64                 `json:"id"`
	ProjectID     int64                 `json:"projectId"`
	IssueID       int64                 `json:"issueId"`
	Content       string                `json:"content"`
	ChangeLog     []IssueChangeLog      `json:"changeLog"`
	CreatedUser   User                  `json:"createdUser"`
	Created       string                `json:"created"`
	Updated       string                `json:"updated"`
	Stars         []Star                `json:"stars"`
	Notifications []CommentNotification `json:"notifications"`
}

type Star struct {
	ID        int64   `json:"id"`
	Comment   *string `json:"comment,omitempty"`
	URL       string  `json:"url"`
	Title     string  `json:"title"`
	Presenter User    `json:"presenter"`
	Created   string  `json:"created"`
}

type StarCount struct {
	Count int64 `json:"count"`
}

type WikiTag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type WikiHistory struct {
	PageID      int64  `json:"pageId"`
	Version     int64  `json:"version"`
	Name        string `json:"name"`
	Content     string `json:"content"`
	CreatedUser User   `json:"createdUser"`
	Created     string `json:"created"`
}

type WikiListItem struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"projectId"`
	Name        string    `json:"name"`
	Tags        []WikiTag `json:"tags"`
	CreatedUser User      `json:"createdUser"`
	Created     string    `json:"created"`
	UpdatedUser User      `json:"updatedUser"`
	Updated     string    `json:"updated"`
}

type Wiki struct {
	ID          int64          `json:"id"`
	ProjectID   int64          `json:"projectId"`
	Name        string         `json:"name"`
	Content     string         `json:"content"`
	Tags        []WikiTag      `json:"tags"`
	Attachments []WikiFileInfo `json:"attachments"`
	SharedFiles []SharedFile   `json:"sharedFiles"`
	Stars       []Star         `json:"stars"`
	CreatedUser User           `json:"createdUser"`
	Created     string         `json:"created"`
	UpdatedUser User           `json:"updatedUser"`
	Updated     string         `json:"updated"`
}

type RecentlyViewedWiki struct {
	Page    WikiListItem `json:"page"`
	Updated string       `json:"updated"`
}

type WikiCount struct {
	Count int64 `json:"count"`
}

type PullRequestStatus struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type PullRequest struct {
	ID           int64                 `json:"id"`
	ProjectID    int64                 `json:"projectId"`
	RepositoryID int64                 `json:"repositoryId"`
	Number       int64                 `json:"number"`
	Summary      string                `json:"summary"`
	Description  string                `json:"description"`
	Base         string                `json:"base"`
	Branch       string                `json:"branch"`
	Status       PullRequestStatus     `json:"status"`
	Assignee     *User                 `json:"assignee,omitempty"`
	Issue        Issue                 `json:"issue"`
	BaseCommit   *string               `json:"baseCommit,omitempty"`
	BranchCommit *string               `json:"branchCommit,omitempty"`
	MergeCommit  *string               `json:"mergeCommit,omitempty"`
	CloseAt      *string               `json:"closeAt,omitempty"`
	MergeAt      *string               `json:"mergeAt,omitempty"`
	CreatedUser  User                  `json:"createdUser"`
	Created      string                `json:"created"`
	UpdatedUser  User                  `json:"updatedUser"`
	Updated      string                `json:"updated"`
	Attachments  []PullRequestFileInfo `json:"attachments"`
	Stars        []Star                `json:"stars"`
}

type PullRequestComment struct {
	ID            int64                  `json:"id"`
	Content       string                 `json:"content"`
	ChangeLog     []PullRequestChangeLog `json:"changeLog"`
	CreatedUser   User                   `json:"createdUser"`
	Created       string                 `json:"created"`
	Updated       string                 `json:"updated"`
	Stars         []Star                 `json:"stars"`
	Notifications []CommentNotification  `json:"notifications"`
}

type PullRequestCount struct {
	Count int64 `json:"count"`
}

type PullRequestCommentCount struct {
	Count int64 `json:"count"`
}

type ChangeLog struct {
	Field         string `json:"field"`
	NewValue      string `json:"newValue"`
	OriginalValue string `json:"originalValue"`
}

type AttachmentInfo struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type AttributeInfo struct {
	ID     int64 `json:"id"`
	TypeID int64 `json:"typeId"`
}

type NotificationInfo struct {
	Type string `json:"type"`
}

type IssueChangeLog struct {
	ChangeLog
	AttachmentInfo   AttachmentInfo   `json:"attachmentInfo"`
	AttributeInfo    AttributeInfo    `json:"attributeInfo"`
	NotificationInfo NotificationInfo `json:"notificationInfo"`
}

type GitRepository struct {
	ID           int64   `json:"id"`
	ProjectID    int64   `json:"projectId"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	HookURL      *string `json:"hookUrl,omitempty"`
	HTTPURL      string  `json:"httpUrl"`
	SSHURL       string  `json:"sshUrl"`
	DisplayOrder int64   `json:"displayOrder"`
	PushedAt     *string `json:"pushedAt,omitempty"`
	CreatedUser  User    `json:"createdUser"`
	Created      string  `json:"created"`
	UpdatedUser  User    `json:"updatedUser"`
	Updated      string  `json:"updated"`
}

type WatchingListItem struct {
	ID                  int64  `json:"id"`
	ResourceAlreadyRead bool   `json:"resourceAlreadyRead"`
	Note                string `json:"note"`
	Type                string `json:"type"`
	Issue               Issue  `json:"issue"`
	LastContentUpdated  string `json:"lastContentUpdated"`
	Created             string `json:"created"`
	Updated             string `json:"updated"`
}

type WatchingListCount struct {
	Count int64 `json:"count"`
}

type Team struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Members      []User `json:"members"`
	DisplayOrder *int64 `json:"displayOrder,omitempty"`
	CreatedUser  User   `json:"createdUser"`
	Created      string `json:"created"`
	UpdatedUser  User   `json:"updatedUser"`
	Updated      string `json:"updated"`
}

type Notification struct {
	ID                   int64                 `json:"id"`
	AlreadyRead          bool                  `json:"alreadyRead"`
	Reason               int64                 `json:"reason"`
	ResourceAlreadyRead  bool                  `json:"resourceAlreadyRead"`
	Project              Project               `json:"project"`
	Issue                *Issue                `json:"issue,omitempty"`
	Comment              *IssueComment         `json:"comment,omitempty"`
	PullRequest          *PullRequest          `json:"pullRequest,omitempty"`
	PullRequestComment   *PullRequestComment   `json:"pullRequestComment,omitempty"`
	Document             *Document             `json:"document,omitempty"`
	DocumentComment      *DocumentComment      `json:"documentComment,omitempty"`
	DocumentCommentReply *DocumentCommentReply `json:"documentCommentReply,omitempty"`
	Sender               User                  `json:"sender"`
	Created              string                `json:"created"`
}

type NotificationCount struct {
	Count int64 `json:"count"`
}

type Webhook struct {
	ID              int64               `json:"id"`
	Name            string              `json:"name"`
	Description     string              `json:"description"`
	HookURL         string              `json:"hookUrl"`
	AllEvent        bool                `json:"allEvent"`
	ActivityTypeIds []WebhookActivityID `json:"activityTypeIds"`
	CreatedUser     User                `json:"createdUser"`
	Created         string              `json:"created"`
	UpdatedUser     User                `json:"updatedUser"`
	Updated         string              `json:"updated"`
}

type License struct {
	Active                            bool   `json:"active"`
	AttachmentLimit                   int64  `json:"attachmentLimit"`
	AttachmentLimitPerFile            int64  `json:"attachmentLimitPerFile"`
	AttachmentNumLimit                int64  `json:"attachmentNumLimit"`
	Attribute                         bool   `json:"attribute"`
	AttributeLimit                    int64  `json:"attributeLimit"`
	Burndown                          bool   `json:"burndown"`
	CommentLimit                      int64  `json:"commentLimit"`
	ComponentLimit                    int64  `json:"componentLimit"`
	FileSharing                       bool   `json:"fileSharing"`
	Gantt                             bool   `json:"gantt"`
	Git                               bool   `json:"git"`
	GrandchildIssueEnabled            *bool  `json:"grandchildIssueEnabled,omitempty"`
	IssueLimit                        int64  `json:"issueLimit"`
	LicenceTypeID                     int64  `json:"licenceTypeId"`
	LimitDate                         string `json:"limitDate"`
	NulabAccount                      bool   `json:"nulabAccount"`
	ParentChildIssue                  bool   `json:"parentChildIssue"`
	PostIssueByMail                   bool   `json:"postIssueByMail"`
	ProjectLimit                      int64  `json:"projectLimit"`
	PullRequestAttachmentLimitPerFile int64  `json:"pullRequestAttachmentLimitPerFile"`
	PullRequestAttachmentNumLimit     int64  `json:"pullRequestAttachmentNumLimit"`
	RemoteAddress                     bool   `json:"remoteAddress"`
	RemoteAddressLimit                int64  `json:"remoteAddressLimit"`
	StartedOn                         string `json:"startedOn"`
	StorageLimit                      int64  `json:"storageLimit"`
	Subversion                        bool   `json:"subversion"`
	SubversionExternal                bool   `json:"subversionExternal"`
	UserLimit                         int64  `json:"userLimit"`
	VersionLimit                      int64  `json:"versionLimit"`
	WikiAttachment                    bool   `json:"wikiAttachment"`
	WikiAttachmentLimitPerFile        int64  `json:"wikiAttachmentLimitPerFile"`
	WikiAttachmentNumLimit            int64  `json:"wikiAttachmentNumLimit"`
}

type RateLimit struct {
	RateLimit APIRateLimits `json:"rateLimit"`
}

type APIRateLimits struct {
	Read   APIRateLimit `json:"read"`
	Update APIRateLimit `json:"update"`
	Search APIRateLimit `json:"search"`
	Icon   APIRateLimit `json:"icon"`
}

type APIRateLimit struct {
	Limit     int64 `json:"limit"`
	Remaining int64 `json:"remaining"`
	Reset     int64 `json:"reset"`
}

// ActivityContent holds the raw JSON payload. Use the activity's Type to
// choose a concrete payload struct when unmarshaling it.
type ActivityContent = json.RawMessage

type UpdateDocumentResponse = UpdatedDocument
type PullRequestChangeLog = ChangeLog

// CustomFieldValue contains a value whose JSON shape depends on FieldTypeID.
type CustomFieldValue struct {
	ID          int64           `json:"id"`
	FieldTypeID CustomFieldType `json:"fieldTypeId"`
	Name        string          `json:"name"`
	Value       json.RawMessage `json:"value"`
	OtherValue  *string         `json:"otherValue,omitempty"`
}
