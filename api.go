package backlog

import (
	"context"
	"errors"
	"net/http"
)

// GetSpace sends GET /api/v2/space.
func (c *Client) GetSpace(ctx context.Context) (Space, error) {
	return requestJSON[Space](ctx, c, http.MethodGet, apiPath("space"), nil)
}

// GetSpaceActivities sends GET /api/v2/space/activities.
func (c *Client) GetSpaceActivities(ctx context.Context, params GetActivitiesParams) ([]Activity, error) {
	return requestJSON[[]Activity](ctx, c, http.MethodGet, apiPath("space/activities"), params)
}

// GetSpaceIcon sends GET /api/v2/space/image.
func (c *Client) GetSpaceIcon(ctx context.Context) (FileData, error) {
	return c.download(ctx, apiPath("space/image"))
}

// GetSpaceNotification sends GET /api/v2/space/notification.
func (c *Client) GetSpaceNotification(ctx context.Context) (SpaceNotification, error) {
	return requestJSON[SpaceNotification](ctx, c, http.MethodGet, apiPath("space/notification"), nil)
}

// PutSpaceNotification sends PUT /api/v2/space/notification.
func (c *Client) PutSpaceNotification(ctx context.Context, params PutSpaceNotificationParams) (SpaceNotification, error) {
	return requestJSON[SpaceNotification](ctx, c, http.MethodPut, apiPath("space/notification"), params)
}

// GetSpaceDiskUsage sends GET /api/v2/space/diskUsage.
func (c *Client) GetSpaceDiskUsage(ctx context.Context) (SpaceDiskUsage, error) {
	return requestJSON[SpaceDiskUsage](ctx, c, http.MethodGet, apiPath("space/diskUsage"), nil)
}

// PostSpaceAttachment sends POST /api/v2/space/attachment.
func (c *Client) PostSpaceAttachment(ctx context.Context, form Upload) (FileInfo, error) {
	return uploadJSON[FileInfo](ctx, c, apiPath("space/attachment"), form)
}

// GetUsers sends GET /api/v2/users.
func (c *Client) GetUsers(ctx context.Context) ([]User, error) {
	return requestJSON[[]User](ctx, c, http.MethodGet, apiPath("users"), nil)
}

// GetUser sends GET /api/v2/users/{segment}.
func (c *Client) GetUser(ctx context.Context, userID int64) (User, error) {
	return requestJSON[User](ctx, c, http.MethodGet, apiPath("users/%s", userID), nil)
}

// PostUser sends POST /api/v2/users.
func (c *Client) PostUser(ctx context.Context, params PostUserParams) (User, error) {
	return requestJSON[User](ctx, c, http.MethodPost, apiPath("users"), params)
}

// PatchUser sends PATCH /api/v2/users/{segment}.
func (c *Client) PatchUser(ctx context.Context, userID int64, params PatchUserParams) (User, error) {
	return requestJSON[User](ctx, c, http.MethodPatch, apiPath("users/%s", userID), params)
}

// DeleteUser sends DELETE /api/v2/users/{segment}.
func (c *Client) DeleteUser(ctx context.Context, userID int64) (User, error) {
	return requestJSON[User](ctx, c, http.MethodDelete, apiPath("users/%s", userID), nil)
}

// GetMyself sends GET /api/v2/users/myself.
func (c *Client) GetMyself(ctx context.Context) (User, error) {
	return requestJSON[User](ctx, c, http.MethodGet, apiPath("users/myself"), nil)
}

// GetUserIcon sends GET /api/v2/users/{segment}/icon.
func (c *Client) GetUserIcon(ctx context.Context, userID int64) (FileData, error) {
	return c.download(ctx, apiPath("users/%s/icon", userID))
}

// GetUserActivities sends GET /api/v2/users/{segment}/activities.
func (c *Client) GetUserActivities(ctx context.Context, userID int64, params GetUserActivitiesParams) ([]Activity, error) {
	return requestJSON[[]Activity](ctx, c, http.MethodGet, apiPath("users/%s/activities", userID), params)
}

// GetUserStars sends GET /api/v2/users/{segment}/stars.
func (c *Client) GetUserStars(ctx context.Context, userID int64, params GetUserStarsParams) ([]Star, error) {
	return requestJSON[[]Star](ctx, c, http.MethodGet, apiPath("users/%s/stars", userID), params)
}

// GetUserStarsCount sends GET /api/v2/users/{segment}/stars/count.
func (c *Client) GetUserStarsCount(ctx context.Context, userID int64, params GetUserStarsCountParams) (StarCount, error) {
	return requestJSON[StarCount](ctx, c, http.MethodGet, apiPath("users/%s/stars/count", userID), params)
}

// GetRecentlyViewedIssues sends GET /api/v2/users/myself/recentlyViewedIssues.
func (c *Client) GetRecentlyViewedIssues(ctx context.Context, params GetRecentlyViewedParams) ([]RecentlyViewedIssue, error) {
	return requestJSON[[]RecentlyViewedIssue](ctx, c, http.MethodGet, apiPath("users/myself/recentlyViewedIssues"), params)
}

// GetRecentlyViewedProjects sends GET /api/v2/users/myself/recentlyViewedProjects.
func (c *Client) GetRecentlyViewedProjects(ctx context.Context, params GetRecentlyViewedParams) ([]RecentlyViewedProject, error) {
	return requestJSON[[]RecentlyViewedProject](ctx, c, http.MethodGet, apiPath("users/myself/recentlyViewedProjects"), params)
}

// GetRecentlyViewedWikis sends GET /api/v2/users/myself/recentlyViewedWikis.
func (c *Client) GetRecentlyViewedWikis(ctx context.Context, params GetRecentlyViewedParams) ([]RecentlyViewedWiki, error) {
	return requestJSON[[]RecentlyViewedWiki](ctx, c, http.MethodGet, apiPath("users/myself/recentlyViewedWikis"), params)
}

// GetProjectStatuses sends GET /api/v2/projects/{segment}/statuses.
func (c *Client) GetProjectStatuses(ctx context.Context, projectIDOrKey IDOrKey) ([]ProjectStatus, error) {
	return requestJSON[[]ProjectStatus](ctx, c, http.MethodGet, apiPath("projects/%s/statuses", projectIDOrKey), nil)
}

// GetResolutions sends GET /api/v2/resolutions.
func (c *Client) GetResolutions(ctx context.Context) ([]Resolution, error) {
	return requestJSON[[]Resolution](ctx, c, http.MethodGet, apiPath("resolutions"), nil)
}

// GetPriorities sends GET /api/v2/priorities.
func (c *Client) GetPriorities(ctx context.Context) ([]Priority, error) {
	return requestJSON[[]Priority](ctx, c, http.MethodGet, apiPath("priorities"), nil)
}

// GetProjects sends GET /api/v2/projects.
func (c *Client) GetProjects(ctx context.Context, params *GetProjectsParams) ([]Project, error) {
	return requestJSON[[]Project](ctx, c, http.MethodGet, apiPath("projects"), params)
}

// PostProject sends POST /api/v2/projects.
func (c *Client) PostProject(ctx context.Context, params PostProjectParams) (Project, error) {
	return requestJSON[Project](ctx, c, http.MethodPost, apiPath("projects"), params)
}

// GetProject sends GET /api/v2/projects/{segment}.
func (c *Client) GetProject(ctx context.Context, projectIDOrKey IDOrKey) (Project, error) {
	return requestJSON[Project](ctx, c, http.MethodGet, apiPath("projects/%s", projectIDOrKey), nil)
}

// PatchProject sends PATCH /api/v2/projects/{segment}.
func (c *Client) PatchProject(ctx context.Context, projectIDOrKey IDOrKey, params PatchProjectParams) (Project, error) {
	return requestJSON[Project](ctx, c, http.MethodPatch, apiPath("projects/%s", projectIDOrKey), params)
}

// DeleteProject sends DELETE /api/v2/projects/{segment}.
func (c *Client) DeleteProject(ctx context.Context, projectIDOrKey IDOrKey) (Project, error) {
	return requestJSON[Project](ctx, c, http.MethodDelete, apiPath("projects/%s", projectIDOrKey), nil)
}

// GetProjectIcon sends GET /api/v2/projects/{segment}/image.
func (c *Client) GetProjectIcon(ctx context.Context, projectIDOrKey IDOrKey) (FileData, error) {
	return c.download(ctx, apiPath("projects/%s/image", projectIDOrKey))
}

// GetProjectActivities sends GET /api/v2/projects/{segment}/activities.
func (c *Client) GetProjectActivities(ctx context.Context, projectIDOrKey IDOrKey, params GetActivitiesParams) ([]Activity, error) {
	return requestJSON[[]Activity](ctx, c, http.MethodGet, apiPath("projects/%s/activities", projectIDOrKey), params)
}

// PostProjectUser sends POST /api/v2/projects/{segment}/users.
func (c *Client) PostProjectUser(ctx context.Context, projectIDOrKey IDOrKey, userID string) (User, error) {
	return requestJSON[User](ctx, c, http.MethodPost, apiPath("projects/%s/users", projectIDOrKey), Params{"userId": userID})
}

// GetProjectUsers sends GET /api/v2/projects/{segment}/users.
func (c *Client) GetProjectUsers(ctx context.Context, projectIDOrKey IDOrKey) ([]User, error) {
	return requestJSON[[]User](ctx, c, http.MethodGet, apiPath("projects/%s/users", projectIDOrKey), nil)
}

// DeleteProjectUsers sends DELETE /api/v2/projects/{segment}/users.
func (c *Client) DeleteProjectUsers(ctx context.Context, projectIDOrKey IDOrKey, params DeleteProjectUsersParams) (User, error) {
	return requestJSON[User](ctx, c, http.MethodDelete, apiPath("projects/%s/users", projectIDOrKey), params)
}

// PostProjectAdministrators sends POST /api/v2/projects/{segment}/administrators.
func (c *Client) PostProjectAdministrators(ctx context.Context, projectIDOrKey IDOrKey, params PostProjectAdministratorsParams) (User, error) {
	return requestJSON[User](ctx, c, http.MethodPost, apiPath("projects/%s/administrators", projectIDOrKey), params)
}

// GetProjectAdministrators sends GET /api/v2/projects/{segment}/administrators.
func (c *Client) GetProjectAdministrators(ctx context.Context, projectIDOrKey IDOrKey) ([]User, error) {
	return requestJSON[[]User](ctx, c, http.MethodGet, apiPath("projects/%s/administrators", projectIDOrKey), nil)
}

// DeleteProjectAdministrators sends DELETE /api/v2/projects/{segment}/administrators.
func (c *Client) DeleteProjectAdministrators(ctx context.Context, projectIDOrKey IDOrKey, params DeleteProjectAdministratorsParams) (User, error) {
	return requestJSON[User](ctx, c, http.MethodDelete, apiPath("projects/%s/administrators", projectIDOrKey), params)
}

// PostProjectStatus sends POST /api/v2/projects/{segment}/statuses.
func (c *Client) PostProjectStatus(ctx context.Context, projectIDOrKey IDOrKey, params PostStatusParams) (ProjectStatus, error) {
	return requestJSON[ProjectStatus](ctx, c, http.MethodPost, apiPath("projects/%s/statuses", projectIDOrKey), params)
}

// PatchProjectStatus sends PATCH /api/v2/projects/{segment}/statuses/{segment}.
func (c *Client) PatchProjectStatus(ctx context.Context, projectIDOrKey IDOrKey, id int64, params PatchStatusParams) (ProjectStatus, error) {
	return requestJSON[ProjectStatus](ctx, c, http.MethodPatch, apiPath("projects/%s/statuses/%s", projectIDOrKey, id), params)
}

// DeleteProjectStatus sends DELETE /api/v2/projects/{segment}/statuses/{segment}.
func (c *Client) DeleteProjectStatus(ctx context.Context, projectIDOrKey IDOrKey, id int64, substituteStatusID int64) (ProjectStatus, error) {
	return requestJSON[ProjectStatus](ctx, c, http.MethodDelete, apiPath("projects/%s/statuses/%s", projectIDOrKey, id), Params{"substituteStatusId": substituteStatusID})
}

// PatchProjectStatusOrder sends PATCH /api/v2/projects/{segment}/statuses/updateDisplayOrder.
func (c *Client) PatchProjectStatusOrder(ctx context.Context, projectIDOrKey IDOrKey, statusID []int64) ([]ProjectStatus, error) {
	return requestJSON[[]ProjectStatus](ctx, c, http.MethodPatch, apiPath("projects/%s/statuses/updateDisplayOrder", projectIDOrKey), Params{"statusId": statusID})
}

// GetIssueTypes sends GET /api/v2/projects/{segment}/issueTypes.
func (c *Client) GetIssueTypes(ctx context.Context, projectIDOrKey IDOrKey) ([]IssueType, error) {
	return requestJSON[[]IssueType](ctx, c, http.MethodGet, apiPath("projects/%s/issueTypes", projectIDOrKey), nil)
}

// PostIssueType sends POST /api/v2/projects/{segment}/issueTypes.
func (c *Client) PostIssueType(ctx context.Context, projectIDOrKey IDOrKey, params PostIssueTypeParams) (IssueType, error) {
	return requestJSON[IssueType](ctx, c, http.MethodPost, apiPath("projects/%s/issueTypes", projectIDOrKey), params)
}

// PatchIssueType sends PATCH /api/v2/projects/{segment}/issueTypes/{segment}.
func (c *Client) PatchIssueType(ctx context.Context, projectIDOrKey IDOrKey, id int64, params PatchIssueTypeParams) (IssueType, error) {
	return requestJSON[IssueType](ctx, c, http.MethodPatch, apiPath("projects/%s/issueTypes/%s", projectIDOrKey, id), params)
}

// DeleteIssueType sends DELETE /api/v2/projects/{segment}/issueTypes/{segment}.
func (c *Client) DeleteIssueType(ctx context.Context, projectIDOrKey IDOrKey, id int64, params DeleteIssueTypeParams) (IssueType, error) {
	return requestJSON[IssueType](ctx, c, http.MethodDelete, apiPath("projects/%s/issueTypes/%s", projectIDOrKey, id), params)
}

// GetCategories sends GET /api/v2/projects/{segment}/categories.
func (c *Client) GetCategories(ctx context.Context, projectIDOrKey IDOrKey) ([]Category, error) {
	return requestJSON[[]Category](ctx, c, http.MethodGet, apiPath("projects/%s/categories", projectIDOrKey), nil)
}

// PostCategories sends POST /api/v2/projects/{segment}/categories.
func (c *Client) PostCategories(ctx context.Context, projectIDOrKey IDOrKey, params PostCategoriesParams) (Category, error) {
	return requestJSON[Category](ctx, c, http.MethodPost, apiPath("projects/%s/categories", projectIDOrKey), params)
}

// PatchCategories sends PATCH /api/v2/projects/{segment}/categories/{segment}.
func (c *Client) PatchCategories(ctx context.Context, projectIDOrKey IDOrKey, id int64, params PatchCategoriesParams) (Category, error) {
	return requestJSON[Category](ctx, c, http.MethodPatch, apiPath("projects/%s/categories/%s", projectIDOrKey, id), params)
}

// DeleteCategories sends DELETE /api/v2/projects/{segment}/categories/{segment}.
func (c *Client) DeleteCategories(ctx context.Context, projectIDOrKey IDOrKey, id int64) (Category, error) {
	return requestJSON[Category](ctx, c, http.MethodDelete, apiPath("projects/%s/categories/%s", projectIDOrKey, id), nil)
}

// GetVersions sends GET /api/v2/projects/{segment}/versions.
func (c *Client) GetVersions(ctx context.Context, projectIDOrKey IDOrKey) ([]Version, error) {
	return requestJSON[[]Version](ctx, c, http.MethodGet, apiPath("projects/%s/versions", projectIDOrKey), nil)
}

// PostVersions sends POST /api/v2/projects/{segment}/versions.
func (c *Client) PostVersions(ctx context.Context, projectIDOrKey IDOrKey, params PostVersionsParams) (Version, error) {
	return requestJSON[Version](ctx, c, http.MethodPost, apiPath("projects/%s/versions", projectIDOrKey), params)
}

// PatchVersions sends PATCH /api/v2/projects/{segment}/versions/{segment}.
func (c *Client) PatchVersions(ctx context.Context, projectIDOrKey IDOrKey, id int64, params PatchVersionsParams) (Version, error) {
	return requestJSON[Version](ctx, c, http.MethodPatch, apiPath("projects/%s/versions/%s", projectIDOrKey, id), params)
}

// DeleteVersions sends DELETE /api/v2/projects/{segment}/versions/{segment}.
func (c *Client) DeleteVersions(ctx context.Context, projectIDOrKey IDOrKey, id int64) (Version, error) {
	return requestJSON[Version](ctx, c, http.MethodDelete, apiPath("projects/%s/versions/%s", projectIDOrKey, id), nil)
}

// GetCustomFields sends GET /api/v2/projects/{segment}/customFields.
func (c *Client) GetCustomFields(ctx context.Context, projectIDOrKey IDOrKey) ([]CustomField, error) {
	return requestJSON[[]CustomField](ctx, c, http.MethodGet, apiPath("projects/%s/customFields", projectIDOrKey), nil)
}

// PostCustomField sends POST /api/v2/projects/{segment}/customFields.
func (c *Client) PostCustomField(ctx context.Context, projectIDOrKey IDOrKey, params PostCustomFieldParams) (CustomField, error) {
	return requestJSON[CustomField](ctx, c, http.MethodPost, apiPath("projects/%s/customFields", projectIDOrKey), params)
}

// PatchCustomField sends PATCH /api/v2/projects/{segment}/customFields/{segment}.
func (c *Client) PatchCustomField(ctx context.Context, projectIDOrKey IDOrKey, id int64, params PatchCustomFieldParams) (CustomField, error) {
	return requestJSON[CustomField](ctx, c, http.MethodPatch, apiPath("projects/%s/customFields/%s", projectIDOrKey, id), params)
}

// DeleteCustomField sends DELETE /api/v2/projects/{segment}/customFields/{segment}.
func (c *Client) DeleteCustomField(ctx context.Context, projectIDOrKey IDOrKey, id int64) (CustomField, error) {
	return requestJSON[CustomField](ctx, c, http.MethodDelete, apiPath("projects/%s/customFields/%s", projectIDOrKey, id), nil)
}

// PostCustomFieldItem sends POST /api/v2/projects/{segment}/customFields/{segment}/items.
func (c *Client) PostCustomFieldItem(ctx context.Context, projectIDOrKey IDOrKey, id int64, params PostCustomFieldItemParams) (CustomField, error) {
	return requestJSON[CustomField](ctx, c, http.MethodPost, apiPath("projects/%s/customFields/%s/items", projectIDOrKey, id), params)
}

// PatchCustomFieldItem sends PATCH /api/v2/projects/{segment}/customFields/{segment}/items/{segment}.
func (c *Client) PatchCustomFieldItem(ctx context.Context, projectIDOrKey IDOrKey, id int64, itemID int64, params PatchCustomFieldItemParams) (CustomField, error) {
	return requestJSON[CustomField](ctx, c, http.MethodPatch, apiPath("projects/%s/customFields/%s/items/%s", projectIDOrKey, id, itemID), params)
}

// DeleteCustomFieldItem sends DELETE /api/v2/projects/{segment}/customFields/{segment}/items/{segment}.
func (c *Client) DeleteCustomFieldItem(ctx context.Context, projectIDOrKey IDOrKey, id int64, itemID int64) (CustomField, error) {
	return requestJSON[CustomField](ctx, c, http.MethodDelete, apiPath("projects/%s/customFields/%s/items/%s", projectIDOrKey, id, itemID), nil)
}

// GetSharedFiles sends GET /api/v2/projects/{segment}/files/metadata/{segment}.
func (c *Client) GetSharedFiles(ctx context.Context, projectIDOrKey IDOrKey, path string, params GetSharedFilesParams) ([]SharedFile, error) {
	return requestJSON[[]SharedFile](ctx, c, http.MethodGet, apiPath("projects/%s/files/metadata/%s", projectIDOrKey, filePath(path)), params)
}

// GetSharedFile sends GET /api/v2/projects/{segment}/files/{segment}.
func (c *Client) GetSharedFile(ctx context.Context, projectIDOrKey IDOrKey, sharedFileID int64) (FileData, error) {
	return c.download(ctx, apiPath("projects/%s/files/%s", projectIDOrKey, sharedFileID))
}

// GetProjectsDiskUsage sends GET /api/v2/projects/{segment}/diskUsage.
func (c *Client) GetProjectsDiskUsage(ctx context.Context, projectIDOrKey IDOrKey) (ProjectDiskUsage, error) {
	return requestJSON[ProjectDiskUsage](ctx, c, http.MethodGet, apiPath("projects/%s/diskUsage", projectIDOrKey), nil)
}

// GetWebhooks sends GET /api/v2/projects/{segment}/webhooks.
func (c *Client) GetWebhooks(ctx context.Context, projectIDOrKey IDOrKey) ([]Webhook, error) {
	return requestJSON[[]Webhook](ctx, c, http.MethodGet, apiPath("projects/%s/webhooks", projectIDOrKey), nil)
}

// PostWebhook sends POST /api/v2/projects/{segment}/webhooks.
func (c *Client) PostWebhook(ctx context.Context, projectIDOrKey IDOrKey, params PostWebhookParams) (Webhook, error) {
	return requestJSON[Webhook](ctx, c, http.MethodPost, apiPath("projects/%s/webhooks", projectIDOrKey), params)
}

// GetWebhook sends GET /api/v2/projects/{segment}/webhooks/{segment}.
func (c *Client) GetWebhook(ctx context.Context, projectIDOrKey IDOrKey, webhookID string) (Webhook, error) {
	return requestJSON[Webhook](ctx, c, http.MethodGet, apiPath("projects/%s/webhooks/%s", projectIDOrKey, webhookID), nil)
}

// PatchWebhook sends PATCH /api/v2/projects/{segment}/webhooks/{segment}.
func (c *Client) PatchWebhook(ctx context.Context, projectIDOrKey IDOrKey, webhookID string, params PatchWebhookParams) (Webhook, error) {
	return requestJSON[Webhook](ctx, c, http.MethodPatch, apiPath("projects/%s/webhooks/%s", projectIDOrKey, webhookID), params)
}

// DeleteWebhook sends DELETE /api/v2/projects/{segment}/webhooks/{segment}.
func (c *Client) DeleteWebhook(ctx context.Context, projectIDOrKey IDOrKey, webhookID string) (Webhook, error) {
	return requestJSON[Webhook](ctx, c, http.MethodDelete, apiPath("projects/%s/webhooks/%s", projectIDOrKey, webhookID), nil)
}

// GetIssues sends GET /api/v2/issues.
func (c *Client) GetIssues(ctx context.Context, params *GetIssuesParams) ([]Issue, error) {
	return requestJSON[[]Issue](ctx, c, http.MethodGet, apiPath("issues"), params)
}

// GetIssuesCount sends GET /api/v2/issues/count.
func (c *Client) GetIssuesCount(ctx context.Context, params *GetIssuesParams) (IssueCount, error) {
	return requestJSON[IssueCount](ctx, c, http.MethodGet, apiPath("issues/count"), params)
}

// PostIssue sends POST /api/v2/issues.
func (c *Client) PostIssue(ctx context.Context, params PostIssueParams) (Issue, error) {
	return requestJSON[Issue](ctx, c, http.MethodPost, apiPath("issues"), params)
}

// PatchIssue sends PATCH /api/v2/issues/{segment}.
func (c *Client) PatchIssue(ctx context.Context, issueIDOrKey IDOrKey, params PatchIssueParams) (Issue, error) {
	return requestJSON[Issue](ctx, c, http.MethodPatch, apiPath("issues/%s", issueIDOrKey), params)
}

// GetIssue sends GET /api/v2/issues/{segment}.
func (c *Client) GetIssue(ctx context.Context, issueIDOrKey IDOrKey, params *GetIssueParams) (Issue, error) {
	return requestJSON[Issue](ctx, c, http.MethodGet, apiPath("issues/%s", issueIDOrKey), params)
}

// DeleteIssue sends DELETE /api/v2/issues/{segment}.
func (c *Client) DeleteIssue(ctx context.Context, issueIDOrKey IDOrKey) (Issue, error) {
	return requestJSON[Issue](ctx, c, http.MethodDelete, apiPath("issues/%s", issueIDOrKey), nil)
}

// GetIssueComments sends GET /api/v2/issues/{segment}/comments.
func (c *Client) GetIssueComments(ctx context.Context, issueIDOrKey IDOrKey, params GetIssueCommentsParams) ([]IssueComment, error) {
	return requestJSON[[]IssueComment](ctx, c, http.MethodGet, apiPath("issues/%s/comments", issueIDOrKey), params)
}

// PostIssueComments sends POST /api/v2/issues/{segment}/comments.
func (c *Client) PostIssueComments(ctx context.Context, issueIDOrKey IDOrKey, params PostIssueCommentsParams) (IssueComment, error) {
	return requestJSON[IssueComment](ctx, c, http.MethodPost, apiPath("issues/%s/comments", issueIDOrKey), params)
}

// GetIssueCommentsCount sends GET /api/v2/issues/{segment}/comments/count.
func (c *Client) GetIssueCommentsCount(ctx context.Context, issueIDOrKey IDOrKey) (IssueCommentCount, error) {
	return requestJSON[IssueCommentCount](ctx, c, http.MethodGet, apiPath("issues/%s/comments/count", issueIDOrKey), nil)
}

// GetIssueComment sends GET /api/v2/issues/{segment}/comments/{segment}.
func (c *Client) GetIssueComment(ctx context.Context, issueIDOrKey IDOrKey, commentID int64) (IssueComment, error) {
	return requestJSON[IssueComment](ctx, c, http.MethodGet, apiPath("issues/%s/comments/%s", issueIDOrKey, commentID), nil)
}

// DeleteIssueComment sends DELETE /api/v2/issues/{segment}/comments/{segment}.
func (c *Client) DeleteIssueComment(ctx context.Context, issueIDOrKey IDOrKey, commentID int64) (IssueComment, error) {
	return requestJSON[IssueComment](ctx, c, http.MethodDelete, apiPath("issues/%s/comments/%s", issueIDOrKey, commentID), nil)
}

// PatchIssueComment sends PATCH /api/v2/issues/{segment}/comments/{segment}.
func (c *Client) PatchIssueComment(ctx context.Context, issueIDOrKey IDOrKey, commentID int64, params PatchIssueCommentParams) (IssueComment, error) {
	return requestJSON[IssueComment](ctx, c, http.MethodPatch, apiPath("issues/%s/comments/%s", issueIDOrKey, commentID), params)
}

// GetIssueCommentNotifications sends GET /api/v2/issues/{segment}/comments/{segment}/notifications.
func (c *Client) GetIssueCommentNotifications(ctx context.Context, issueIDOrKey IDOrKey, commentID int64) ([]CommentNotification, error) {
	return requestJSON[[]CommentNotification](ctx, c, http.MethodGet, apiPath("issues/%s/comments/%s/notifications", issueIDOrKey, commentID), nil)
}

// PostIssueCommentNotifications sends POST /api/v2/issues/{segment}/comments/{segment}/notifications.
func (c *Client) PostIssueCommentNotifications(ctx context.Context, issueIDOrKey IDOrKey, commentID int64, params IssueCommentNotifications) (IssueComment, error) {
	return requestJSON[IssueComment](ctx, c, http.MethodPost, apiPath("issues/%s/comments/%s/notifications", issueIDOrKey, commentID), params)
}

// GetIssueAttachments sends GET /api/v2/issues/{segment}/attachments.
func (c *Client) GetIssueAttachments(ctx context.Context, issueIDOrKey IDOrKey) ([]IssueFileInfo, error) {
	return requestJSON[[]IssueFileInfo](ctx, c, http.MethodGet, apiPath("issues/%s/attachments", issueIDOrKey), nil)
}

// GetIssueAttachment sends GET /api/v2/issues/{segment}/attachments/{segment}.
func (c *Client) GetIssueAttachment(ctx context.Context, issueIDOrKey IDOrKey, attachmentID int64) (FileData, error) {
	return c.download(ctx, apiPath("issues/%s/attachments/%s", issueIDOrKey, attachmentID))
}

// DeleteIssueAttachment sends DELETE /api/v2/issues/{segment}/attachments/{segment}.
func (c *Client) DeleteIssueAttachment(ctx context.Context, issueIDOrKey IDOrKey, attachmentID string) (IssueFileInfo, error) {
	return requestJSON[IssueFileInfo](ctx, c, http.MethodDelete, apiPath("issues/%s/attachments/%s", issueIDOrKey, attachmentID), nil)
}

// GetIssueParticipants sends GET /api/v2/issues/{segment}/participants.
func (c *Client) GetIssueParticipants(ctx context.Context, issueIDOrKey IDOrKey) ([]User, error) {
	return requestJSON[[]User](ctx, c, http.MethodGet, apiPath("issues/%s/participants", issueIDOrKey), nil)
}

// GetIssueSharedFiles sends GET /api/v2/issues/{segment}/sharedFiles.
func (c *Client) GetIssueSharedFiles(ctx context.Context, issueIDOrKey IDOrKey) ([]SharedFile, error) {
	return requestJSON[[]SharedFile](ctx, c, http.MethodGet, apiPath("issues/%s/sharedFiles", issueIDOrKey), nil)
}

// LinkIssueSharedFiles sends POST /api/v2/issues/{segment}/sharedFiles.
func (c *Client) LinkIssueSharedFiles(ctx context.Context, issueIDOrKey IDOrKey, params LinkIssueSharedFilesParams) ([]SharedFile, error) {
	return requestJSON[[]SharedFile](ctx, c, http.MethodPost, apiPath("issues/%s/sharedFiles", issueIDOrKey), params)
}

// UnlinkIssueSharedFile sends DELETE /api/v2/issues/{segment}/sharedFiles/{segment}.
func (c *Client) UnlinkIssueSharedFile(ctx context.Context, issueIDOrKey IDOrKey, id int64) (SharedFile, error) {
	return requestJSON[SharedFile](ctx, c, http.MethodDelete, apiPath("issues/%s/sharedFiles/%s", issueIDOrKey, id), nil)
}

// GetRelatedIssues sends GET /api/v2/issues/{segment}/relatedIssues.
func (c *Client) GetRelatedIssues(ctx context.Context, issueIDOrKey IDOrKey) ([]RelatedIssue, error) {
	return requestJSON[[]RelatedIssue](ctx, c, http.MethodGet, apiPath("issues/%s/relatedIssues", issueIDOrKey), nil)
}

// AddRelatedIssue sends POST /api/v2/issues/{segment}/relatedIssues.
func (c *Client) AddRelatedIssue(ctx context.Context, issueIDOrKey IDOrKey, params AddRelatedIssueParams) (RelatedIssue, error) {
	return requestJSON[RelatedIssue](ctx, c, http.MethodPost, apiPath("issues/%s/relatedIssues", issueIDOrKey), params)
}

// RemoveRelatedIssue sends DELETE /api/v2/issues/{segment}/relatedIssues/{segment}.
func (c *Client) RemoveRelatedIssue(ctx context.Context, issueIDOrKey IDOrKey, relatedIssueID int64) (RelatedIssue, error) {
	return requestJSON[RelatedIssue](ctx, c, http.MethodDelete, apiPath("issues/%s/relatedIssues/%s", issueIDOrKey, relatedIssueID), nil)
}

// GetWikis sends GET /api/v2/wikis.
func (c *Client) GetWikis(ctx context.Context, params GetWikisParams) ([]WikiListItem, error) {
	return requestJSON[[]WikiListItem](ctx, c, http.MethodGet, apiPath("wikis"), params)
}

// GetWikisCount sends GET /api/v2/wikis/count.
func (c *Client) GetWikisCount(ctx context.Context, projectIDOrKey IDOrKey) (WikiCount, error) {
	return requestJSON[WikiCount](ctx, c, http.MethodGet, apiPath("wikis/count"), Params{"projectIdOrKey": projectIDOrKey})
}

// GetWikisTags sends GET /api/v2/wikis/tags.
func (c *Client) GetWikisTags(ctx context.Context, projectIDOrKey IDOrKey) ([]WikiTag, error) {
	return requestJSON[[]WikiTag](ctx, c, http.MethodGet, apiPath("wikis/tags"), Params{"projectIdOrKey": projectIDOrKey})
}

// PostWiki sends POST /api/v2/wikis.
func (c *Client) PostWiki(ctx context.Context, params PostWikiParams) (Wiki, error) {
	return requestJSON[Wiki](ctx, c, http.MethodPost, apiPath("wikis"), params)
}

// GetWiki sends GET /api/v2/wikis/{segment}.
func (c *Client) GetWiki(ctx context.Context, wikiID int64) (Wiki, error) {
	return requestJSON[Wiki](ctx, c, http.MethodGet, apiPath("wikis/%s", wikiID), nil)
}

// PatchWiki sends PATCH /api/v2/wikis/{segment}.
func (c *Client) PatchWiki(ctx context.Context, wikiID int64, params PatchWikiParams) (Wiki, error) {
	return requestJSON[Wiki](ctx, c, http.MethodPatch, apiPath("wikis/%s", wikiID), params)
}

// DeleteWiki sends DELETE /api/v2/wikis/{segment}.
func (c *Client) DeleteWiki(ctx context.Context, wikiID int64, mailNotify bool) (Wiki, error) {
	return requestJSON[Wiki](ctx, c, http.MethodDelete, apiPath("wikis/%s", wikiID), Params{"mailNotify": mailNotify})
}

// GetWikisAttachments sends GET /api/v2/wikis/{segment}/attachments.
func (c *Client) GetWikisAttachments(ctx context.Context, wikiID int64) ([]WikiFileInfo, error) {
	return requestJSON[[]WikiFileInfo](ctx, c, http.MethodGet, apiPath("wikis/%s/attachments", wikiID), nil)
}

// PostWikisAttachments sends POST /api/v2/wikis/{segment}/attachments.
func (c *Client) PostWikisAttachments(ctx context.Context, wikiID int64, attachmentID []int64) ([]WikiFileInfo, error) {
	return requestJSON[[]WikiFileInfo](ctx, c, http.MethodPost, apiPath("wikis/%s/attachments", wikiID), Params{"attachmentId": attachmentID})
}

// GetWikiAttachment sends GET /api/v2/wikis/{segment}/attachments/{segment}.
func (c *Client) GetWikiAttachment(ctx context.Context, wikiID int64, attachmentID int64) (FileData, error) {
	return c.download(ctx, apiPath("wikis/%s/attachments/%s", wikiID, attachmentID))
}

// DeleteWikisAttachments sends DELETE /api/v2/wikis/{segment}/attachments/{segment}.
func (c *Client) DeleteWikisAttachments(ctx context.Context, wikiID int64, attachmentID int64) (WikiFileInfo, error) {
	return requestJSON[WikiFileInfo](ctx, c, http.MethodDelete, apiPath("wikis/%s/attachments/%s", wikiID, attachmentID), nil)
}

// GetWikisSharedFiles sends GET /api/v2/wikis/{segment}/sharedFiles.
func (c *Client) GetWikisSharedFiles(ctx context.Context, wikiID int64) ([]SharedFile, error) {
	return requestJSON[[]SharedFile](ctx, c, http.MethodGet, apiPath("wikis/%s/sharedFiles", wikiID), nil)
}

// LinkWikisSharedFiles sends POST /api/v2/wikis/{segment}/sharedFiles.
func (c *Client) LinkWikisSharedFiles(ctx context.Context, wikiID int64, fileID []int64) ([]SharedFile, error) {
	return requestJSON[[]SharedFile](ctx, c, http.MethodPost, apiPath("wikis/%s/sharedFiles", wikiID), Params{"fileId": fileID})
}

// UnlinkWikisSharedFiles sends DELETE /api/v2/wikis/{segment}/sharedFiles/{segment}.
func (c *Client) UnlinkWikisSharedFiles(ctx context.Context, wikiID int64, id int64) (SharedFile, error) {
	return requestJSON[SharedFile](ctx, c, http.MethodDelete, apiPath("wikis/%s/sharedFiles/%s", wikiID, id), nil)
}

// GetDocuments sends GET /api/v2/documents.
func (c *Client) GetDocuments(ctx context.Context, params GetDocumentsParams) ([]Document, error) {
	return requestJSON[[]Document](ctx, c, http.MethodGet, apiPath("documents"), params)
}

// GetDocumentTree sends GET /api/v2/documents/tree.
func (c *Client) GetDocumentTree(ctx context.Context, projectIDOrKey IDOrKey) (DocumentTree, error) {
	return requestJSON[DocumentTree](ctx, c, http.MethodGet, apiPath("documents/tree"), Params{"projectIdOrKey": projectIDOrKey})
}

// GetDocument sends GET /api/v2/documents/{segment}.
func (c *Client) GetDocument(ctx context.Context, documentID string) (Document, error) {
	return requestJSON[Document](ctx, c, http.MethodGet, apiPath("documents/%s", documentID), nil)
}

// GetDocumentComments sends GET /api/v2/documents/{segment}/comments.
func (c *Client) GetDocumentComments(ctx context.Context, documentID string) ([]DocumentComment, error) {
	return requestJSON[[]DocumentComment](ctx, c, http.MethodGet, apiPath("documents/%s/comments", documentID), nil)
}

// DownloadDocumentAttachment sends GET /api/v2/documents/{segment}/attachments/{segment}.
func (c *Client) DownloadDocumentAttachment(ctx context.Context, documentID string, attachmentID int64) (FileData, error) {
	return c.download(ctx, apiPath("documents/%s/attachments/%s", documentID, attachmentID))
}

// AddDocumentAttachment sends POST /api/v2/documents/{segment}/attachments.
// Use NewFileUpload to send the file directly.
func (c *Client) AddDocumentAttachment(ctx context.Context, documentID string, form Upload) (DocumentFileInfo, error) {
	return uploadJSON[DocumentFileInfo](ctx, c, apiPath("documents/%s/attachments", documentID), form)
}

// AddDocument sends POST /api/v2/documents.
func (c *Client) AddDocument(ctx context.Context, params AddDocumentParams) (Document, error) {
	return requestJSON[Document](ctx, c, http.MethodPost, apiPath("documents"), params)
}

// UpdateDocument sends PATCH /api/v2/documents/{segment}.
// Provide a title, an emoji, or both.
func (c *Client) UpdateDocument(ctx context.Context, documentID string, params UpdateDocumentParams) (UpdateDocumentResponse, error) {
	if params.Title == nil && params.Emoji == nil {
		return UpdateDocumentResponse{}, errors.New("specify title or emoji")
	}
	return requestJSON[UpdateDocumentResponse](ctx, c, http.MethodPatch, apiPath("documents/%s", documentID), params)
}

// UpdateDocumentContent sends PATCH /api/v2/documents/{segment}/content.
// The content replaces the entire document body and uses Pandoc Markdown.
func (c *Client) UpdateDocumentContent(ctx context.Context, documentID string, content string) (UpdateDocumentContentResponse, error) {
	return requestJSON[UpdateDocumentContentResponse](ctx, c, http.MethodPatch, apiPath("documents/%s/content", documentID), Params{"content": content})
}

// DeleteDocument sends DELETE /api/v2/documents/{segment}.
func (c *Client) DeleteDocument(ctx context.Context, documentID string) (Document, error) {
	return requestJSON[Document](ctx, c, http.MethodDelete, apiPath("documents/%s", documentID), nil)
}

// GetWikisHistory sends GET /api/v2/wikis/{segment}/history.
func (c *Client) GetWikisHistory(ctx context.Context, wikiID int64, params GetWikisHistoryParams) ([]WikiHistory, error) {
	return requestJSON[[]WikiHistory](ctx, c, http.MethodGet, apiPath("wikis/%s/history", wikiID), params)
}

// GetWikisStars sends GET /api/v2/wikis/{segment}/stars.
func (c *Client) GetWikisStars(ctx context.Context, wikiID int64) ([]Star, error) {
	return requestJSON[[]Star](ctx, c, http.MethodGet, apiPath("wikis/%s/stars", wikiID), nil)
}

// PostStar sends POST /api/v2/stars.
func (c *Client) PostStar(ctx context.Context, params PostStarParams) error {
	return requestEmpty(ctx, c, http.MethodPost, apiPath("stars"), params)
}

// RemoveStar sends DELETE /api/v2/stars/{segment}.
func (c *Client) RemoveStar(ctx context.Context, starID int64) error {
	return requestEmpty(ctx, c, http.MethodDelete, apiPath("stars/%s", starID), nil)
}

// GetNotifications sends GET /api/v2/notifications.
func (c *Client) GetNotifications(ctx context.Context, params GetNotificationsParams) ([]Notification, error) {
	return requestJSON[[]Notification](ctx, c, http.MethodGet, apiPath("notifications"), params)
}

// GetNotificationsCount sends GET /api/v2/notifications/count.
func (c *Client) GetNotificationsCount(ctx context.Context, params GetNotificationsCountParams) (NotificationCount, error) {
	return requestJSON[NotificationCount](ctx, c, http.MethodGet, apiPath("notifications/count"), params)
}

// ResetNotificationsMarkAsRead sends POST /api/v2/notifications/markAsRead.
func (c *Client) ResetNotificationsMarkAsRead(ctx context.Context) (NotificationCount, error) {
	return requestJSON[NotificationCount](ctx, c, http.MethodPost, apiPath("notifications/markAsRead"), nil)
}

// MarkAsReadNotification sends POST /api/v2/notifications/{segment}/markAsRead.
func (c *Client) MarkAsReadNotification(ctx context.Context, id int64) error {
	return requestEmpty(ctx, c, http.MethodPost, apiPath("notifications/%s/markAsRead", id), nil)
}

// GetGitRepositories sends GET /api/v2/projects/{segment}/git/repositories.
func (c *Client) GetGitRepositories(ctx context.Context, projectIDOrKey IDOrKey) ([]GitRepository, error) {
	return requestJSON[[]GitRepository](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories", projectIDOrKey), nil)
}

// GetGitRepository sends GET /api/v2/projects/{segment}/git/repositories/{segment}.
func (c *Client) GetGitRepository(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string) (GitRepository, error) {
	return requestJSON[GitRepository](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s", projectIDOrKey, repoIDOrName), nil)
}

// GetPullRequests sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests.
func (c *Client) GetPullRequests(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, params GetPullRequestsParams) ([]PullRequest, error) {
	return requestJSON[[]PullRequest](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s/pullRequests", projectIDOrKey, repoIDOrName), params)
}

// GetPullRequestsCount sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/count.
func (c *Client) GetPullRequestsCount(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, params GetPullRequestsParams) (PullRequestCount, error) {
	return requestJSON[PullRequestCount](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s/pullRequests/count", projectIDOrKey, repoIDOrName), params)
}

// PostPullRequest sends POST /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests.
func (c *Client) PostPullRequest(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, params PostPullRequestParams) (PullRequest, error) {
	return requestJSON[PullRequest](ctx, c, http.MethodPost, apiPath("projects/%s/git/repositories/%s/pullRequests", projectIDOrKey, repoIDOrName), params)
}

// GetPullRequest sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}.
func (c *Client) GetPullRequest(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64) (PullRequest, error) {
	return requestJSON[PullRequest](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s/pullRequests/%s", projectIDOrKey, repoIDOrName, number), nil)
}

// PatchPullRequest sends PATCH /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}.
func (c *Client) PatchPullRequest(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64, params PatchPullRequestParams) (PullRequest, error) {
	return requestJSON[PullRequest](ctx, c, http.MethodPatch, apiPath("projects/%s/git/repositories/%s/pullRequests/%s", projectIDOrKey, repoIDOrName, number), params)
}

// GetPullRequestComments sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/comments.
func (c *Client) GetPullRequestComments(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64, params GetPullRequestCommentsParams) ([]PullRequestComment, error) {
	return requestJSON[[]PullRequestComment](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/comments", projectIDOrKey, repoIDOrName, number), params)
}

// PostPullRequestComments sends POST /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/comments.
func (c *Client) PostPullRequestComments(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64, params PostPullRequestCommentsParams) (PullRequestComment, error) {
	return requestJSON[PullRequestComment](ctx, c, http.MethodPost, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/comments", projectIDOrKey, repoIDOrName, number), params)
}

// GetPullRequestCommentsCount sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/comments/count.
func (c *Client) GetPullRequestCommentsCount(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64) (PullRequestCommentCount, error) {
	return requestJSON[PullRequestCommentCount](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/comments/count", projectIDOrKey, repoIDOrName, number), nil)
}

// PatchPullRequestComments sends PATCH /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/comments/{segment}.
func (c *Client) PatchPullRequestComments(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64, commentID int64, params PatchPullRequestCommentsParams) (PullRequestComment, error) {
	return requestJSON[PullRequestComment](ctx, c, http.MethodPatch, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/comments/%s", projectIDOrKey, repoIDOrName, number, commentID), params)
}

// GetPullRequestAttachments sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/attachments.
func (c *Client) GetPullRequestAttachments(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64) ([]PullRequestFileInfo, error) {
	return requestJSON[[]PullRequestFileInfo](ctx, c, http.MethodGet, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/attachments", projectIDOrKey, repoIDOrName, number), nil)
}

// GetPullRequestAttachment sends GET /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/attachments/{segment}.
func (c *Client) GetPullRequestAttachment(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64, attachmentID int64) (FileData, error) {
	return c.download(ctx, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/attachments/%s", projectIDOrKey, repoIDOrName, number, attachmentID))
}

// DeletePullRequestAttachment sends DELETE /api/v2/projects/{segment}/git/repositories/{segment}/pullRequests/{segment}/attachments/{segment}.
func (c *Client) DeletePullRequestAttachment(ctx context.Context, projectIDOrKey IDOrKey, repoIDOrName string, number int64, attachmentID int64) (PullRequestFileInfo, error) {
	return requestJSON[PullRequestFileInfo](ctx, c, http.MethodDelete, apiPath("projects/%s/git/repositories/%s/pullRequests/%s/attachments/%s", projectIDOrKey, repoIDOrName, number, attachmentID), nil)
}

// GetWatchingListItems sends GET /api/v2/users/{segment}/watchings.
func (c *Client) GetWatchingListItems(ctx context.Context, userID int64, params *GetWatchingListParams) ([]WatchingListItem, error) {
	return requestJSON[[]WatchingListItem](ctx, c, http.MethodGet, apiPath("users/%s/watchings", userID), params)
}

// GetWatchingListCount sends GET /api/v2/users/{segment}/watchings/count.
func (c *Client) GetWatchingListCount(ctx context.Context, userID int64, params *GetWatchingListCountParams) (WatchingListCount, error) {
	return requestJSON[WatchingListCount](ctx, c, http.MethodGet, apiPath("users/%s/watchings/count", userID), params)
}

// GetWatchingListItem sends GET /api/v2/watchings/{segment}.
func (c *Client) GetWatchingListItem(ctx context.Context, watchID int64) (WatchingListItem, error) {
	return requestJSON[WatchingListItem](ctx, c, http.MethodGet, apiPath("watchings/%s", watchID), nil)
}

// PostWatchingListItem sends POST /api/v2/watchings.
func (c *Client) PostWatchingListItem(ctx context.Context, params PostWatchingListItemParams) (WatchingListItem, error) {
	return requestJSON[WatchingListItem](ctx, c, http.MethodPost, apiPath("watchings"), params)
}

// PatchWatchingListItem sends PATCH /api/v2/watchings/{segment}.
func (c *Client) PatchWatchingListItem(ctx context.Context, watchID int64, note string) (WatchingListItem, error) {
	return requestJSON[WatchingListItem](ctx, c, http.MethodPatch, apiPath("watchings/%s", watchID), Params{"note": note})
}

// DeleteWatchingListItem sends DELETE /api/v2/watchings/{segment}.
func (c *Client) DeleteWatchingListItem(ctx context.Context, watchID int64) (WatchingListItem, error) {
	return requestJSON[WatchingListItem](ctx, c, http.MethodDelete, apiPath("watchings/%s", watchID), nil)
}

// ResetWatchingListItemAsRead sends POST /api/v2/watchings/{segment}/markAsRead.
func (c *Client) ResetWatchingListItemAsRead(ctx context.Context, watchID int64) error {
	return requestEmpty(ctx, c, http.MethodPost, apiPath("watchings/%s/markAsRead", watchID), nil)
}

// GetLicence sends GET /api/v2/space/licence.
func (c *Client) GetLicence(ctx context.Context) (License, error) {
	return requestJSON[License](ctx, c, http.MethodGet, apiPath("space/licence"), nil)
}

// GetTeams sends GET /api/v2/teams.
func (c *Client) GetTeams(ctx context.Context, params *GetTeamsParams) ([]Team, error) {
	return requestJSON[[]Team](ctx, c, http.MethodGet, apiPath("teams"), params)
}

// PostTeam sends POST /api/v2/teams.
func (c *Client) PostTeam(ctx context.Context, params PostTeamParams) (Team, error) {
	return requestJSON[Team](ctx, c, http.MethodPost, apiPath("teams"), params)
}

// GetTeam sends GET /api/v2/teams/{segment}.
func (c *Client) GetTeam(ctx context.Context, teamID int64) (Team, error) {
	return requestJSON[Team](ctx, c, http.MethodGet, apiPath("teams/%s", teamID), nil)
}

// PatchTeam sends PATCH /api/v2/teams/{segment}.
func (c *Client) PatchTeam(ctx context.Context, teamID int64, params PatchTeamParams) (Team, error) {
	return requestJSON[Team](ctx, c, http.MethodPatch, apiPath("teams/%s", teamID), params)
}

// DeleteTeam sends DELETE /api/v2/teams/{segment}.
func (c *Client) DeleteTeam(ctx context.Context, teamID int64) (Team, error) {
	return requestJSON[Team](ctx, c, http.MethodDelete, apiPath("teams/%s", teamID), nil)
}

// GetTeamIcon sends GET /api/v2/teams/{segment}/icon.
func (c *Client) GetTeamIcon(ctx context.Context, teamID int64) (FileData, error) {
	return c.download(ctx, apiPath("teams/%s/icon", teamID))
}

// GetProjectTeams sends GET /api/v2/projects/{segment}/teams.
func (c *Client) GetProjectTeams(ctx context.Context, projectIDOrKey IDOrKey) ([]Team, error) {
	return requestJSON[[]Team](ctx, c, http.MethodGet, apiPath("projects/%s/teams", projectIDOrKey), nil)
}

// PostProjectTeam sends POST /api/v2/projects/{segment}/teams.
func (c *Client) PostProjectTeam(ctx context.Context, projectIDOrKey IDOrKey, teamID int64) (Team, error) {
	return requestJSON[Team](ctx, c, http.MethodPost, apiPath("projects/%s/teams", projectIDOrKey), Params{"teamId": teamID})
}

// DeleteProjectTeam sends DELETE /api/v2/projects/{segment}/teams.
func (c *Client) DeleteProjectTeam(ctx context.Context, projectIDOrKey IDOrKey, teamID int64) (Team, error) {
	return requestJSON[Team](ctx, c, http.MethodDelete, apiPath("projects/%s/teams", projectIDOrKey), Params{"teamId": teamID})
}

// GetRateLimit sends GET /api/v2/rateLimit.
func (c *Client) GetRateLimit(ctx context.Context) (RateLimit, error) {
	return requestJSON[RateLimit](ctx, c, http.MethodGet, apiPath("rateLimit"), nil)
}
