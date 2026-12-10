package backlog

type ClassicRoleType = RoleType

const (
	ClassicRoleTypeAdmin         RoleType = 1
	ClassicRoleTypeUser          RoleType = 2
	ClassicRoleTypeReporter      RoleType = 3
	ClassicRoleTypeViewer        RoleType = 4
	ClassicRoleTypeGuestReporter RoleType = 5
	ClassicRoleTypeGuestViewer   RoleType = 6
)

type NormalRoleType = RoleType

const (
	NormalRoleTypeAdmin                      RoleType = 1
	NormalRoleTypeMemberOrGuest              RoleType = 2
	NormalRoleTypeMemberOrGuestForAddIssues  RoleType = 3
	NormalRoleTypeMemberOrGuestForViewIssues RoleType = 4
)

type ActivityType int64

const (
	ActivityTypeUndefined                   ActivityType = -1
	ActivityTypeIssueCreated                ActivityType = 1
	ActivityTypeIssueUpdated                ActivityType = 2
	ActivityTypeIssueCommented              ActivityType = 3
	ActivityTypeIssueDeleted                ActivityType = 4
	ActivityTypeWikiCreated                 ActivityType = 5
	ActivityTypeWikiUpdated                 ActivityType = 6
	ActivityTypeWikiDeleted                 ActivityType = 7
	ActivityTypeFileAdded                   ActivityType = 8
	ActivityTypeFileUpdated                 ActivityType = 9
	ActivityTypeFileDeleted                 ActivityType = 10
	ActivityTypeSVNCommitted                ActivityType = 11
	ActivityTypeGitPushed                   ActivityType = 12
	ActivityTypeGitRepositoryCreated        ActivityType = 13
	ActivityTypeIssueMultiUpdated           ActivityType = 14
	ActivityTypeProjectUserAdded            ActivityType = 15
	ActivityTypeProjectUserRemoved          ActivityType = 16
	ActivityTypeNotifyAdded                 ActivityType = 17
	ActivityTypePullRequestAdded            ActivityType = 18
	ActivityTypePullRequestUpdated          ActivityType = 19
	ActivityTypePullRequestCommented        ActivityType = 20
	ActivityTypePullRequestMerged           ActivityType = 21
	ActivityTypeMilestoneCreated            ActivityType = 22
	ActivityTypeMilestoneUpdated            ActivityType = 23
	ActivityTypeMilestoneDeleted            ActivityType = 24
	ActivityTypeProjectGroupAdded           ActivityType = 25
	ActivityTypeProjectGroupDeleted         ActivityType = 26
	ActivityTypeIssuesDatesUpdated          ActivityType = 35
	ActivityTypeStatusDeleted               ActivityType = 34
	ActivityTypeDocumentCreated             ActivityType = 36
	ActivityTypeDocumentDeleted             ActivityType = 37
	ActivityTypeDocumentTitleUpdated        ActivityType = 38
	ActivityTypeDocumentCommentCreated      ActivityType = 40
	ActivityTypeDocumentCommentUpdated      ActivityType = 41
	ActivityTypeDocumentCommentDeleted      ActivityType = 42
	ActivityTypeDocumentCommentReplyCreated ActivityType = 43
	ActivityTypeDocumentCommentReplyUpdated ActivityType = 44
	ActivityTypeDocumentCommentReplyDeleted ActivityType = 45
	ActivityTypeDocumentAttachmentCreated   ActivityType = 46
	ActivityTypeIssueMultiCreated           ActivityType = 47
	ActivityTypeDocumentMultiCreated        ActivityType = 48
)

type CustomFieldType int64

const (
	CustomFieldTypeText         CustomFieldType = 1
	CustomFieldTypeTextArea     CustomFieldType = 2
	CustomFieldTypeNumeric      CustomFieldType = 3
	CustomFieldTypeDate         CustomFieldType = 4
	CustomFieldTypeSingleList   CustomFieldType = 5
	CustomFieldTypeMultipleList CustomFieldType = 6
	CustomFieldTypeCheckBox     CustomFieldType = 7
	CustomFieldTypeRadio        CustomFieldType = 8
)

type TextFormattingRule string

const (
	TextFormattingRuleBacklog  TextFormattingRule = "backlog"
	TextFormattingRuleMarkdown TextFormattingRule = "markdown"
)

type Language string

const (
	LanguageEn Language = "en"
	LanguageJa Language = "ja"
)

type IssueTypeColor string

const (
	IssueTypeColorHexE30000 IssueTypeColor = "#e30000"
	IssueTypeColorHex990000 IssueTypeColor = "#990000"
	IssueTypeColorHex934981 IssueTypeColor = "#934981"
	IssueTypeColorHex814FBC IssueTypeColor = "#814fbc"
	IssueTypeColorHex2779CA IssueTypeColor = "#2779ca"
	IssueTypeColorHex007E9A IssueTypeColor = "#007e9a"
	IssueTypeColorHex7EA800 IssueTypeColor = "#7ea800"
	IssueTypeColorHexFF9200 IssueTypeColor = "#ff9200"
	IssueTypeColorHexFF3265 IssueTypeColor = "#ff3265"
	IssueTypeColorHex666665 IssueTypeColor = "#666665"
)

type ProjectStatusColor string

const (
	ProjectStatusColorHexEA2C00 ProjectStatusColor = "#ea2c00"
	ProjectStatusColorHexE87758 ProjectStatusColor = "#e87758"
	ProjectStatusColorHexE07B9A ProjectStatusColor = "#e07b9a"
	ProjectStatusColorHex868CB7 ProjectStatusColor = "#868cb7"
	ProjectStatusColorHex3B9DBD ProjectStatusColor = "#3b9dbd"
	ProjectStatusColorHex4CAF93 ProjectStatusColor = "#4caf93"
	ProjectStatusColorHexB0BE3C ProjectStatusColor = "#b0be3c"
	ProjectStatusColorHexEDA62A ProjectStatusColor = "#eda62a"
	ProjectStatusColorHexF42858 ProjectStatusColor = "#f42858"
	ProjectStatusColorHex393939 ProjectStatusColor = "#393939"
)

type IssueRelationType string

const (
	IssueRelationTypeRELATES IssueRelationType = "RELATES"
)

type ParentChildType int64

const (
	ParentChildTypeAll               ParentChildType = 0
	ParentChildTypeNotChild          ParentChildType = 1
	ParentChildTypeChild             ParentChildType = 2
	ParentChildTypeChildOrGrandchild ParentChildType = 2
	ParentChildTypeNotChildNotParent ParentChildType = 3
	ParentChildTypeStandalone        ParentChildType = 3
	ParentChildTypeParent            ParentChildType = 4
	ParentChildTypeHasChildren       ParentChildType = 4
	ParentChildTypeGrandchildOnly    ParentChildType = 5
	ParentChildTypeChildOnly         ParentChildType = 6
	ParentChildTypeTopLevelOnly      ParentChildType = 7
	ParentChildTypeExcludeGrandchild ParentChildType = 8
	ParentChildTypeExcludeTopLevel   ParentChildType = 9
	ParentChildTypeLeafOnly          ParentChildType = 10
)

type Order string

const (
	OrderAsc  Order = "asc"
	OrderDesc Order = "desc"
)

type IssueExpand string

const (
	IssueExpandChildIssueSummary IssueExpand = "childIssueSummary"
)

type SortKey string

const (
	SortKeyIssueType      SortKey = "issueType"
	SortKeyCategory       SortKey = "category"
	SortKeyVersion        SortKey = "version"
	SortKeyMilestone      SortKey = "milestone"
	SortKeySummary        SortKey = "summary"
	SortKeyStatus         SortKey = "status"
	SortKeyPriority       SortKey = "priority"
	SortKeyAttachment     SortKey = "attachment"
	SortKeySharedFile     SortKey = "sharedFile"
	SortKeyCreated        SortKey = "created"
	SortKeyCreatedUser    SortKey = "createdUser"
	SortKeyUpdated        SortKey = "updated"
	SortKeyUpdatedUser    SortKey = "updatedUser"
	SortKeyAssignee       SortKey = "assignee"
	SortKeyStartDate      SortKey = "startDate"
	SortKeyDueDate        SortKey = "dueDate"
	SortKeyEstimatedHours SortKey = "estimatedHours"
	SortKeyActualHours    SortKey = "actualHours"
	SortKeyChildIssue     SortKey = "childIssue"
)

type RoleType int64
type WebhookActivityID = int64
