-- name: GetActiveAreaVersion :one
SELECT area_versions.id, area_drafts.offset_x, area_drafts.offset_y,
       area_drafts.rotation_radians, area_versions.published_at
FROM area_versions
JOIN area_drafts ON area_drafts.revision = area_versions.draft_revision
ORDER BY area_versions.id DESC
LIMIT 1;

-- name: GetAreaVersion :one
SELECT area_versions.id, area_drafts.offset_x, area_drafts.offset_y,
       area_drafts.rotation_radians, area_versions.published_at
FROM area_versions
JOIN area_drafts ON area_drafts.revision = area_versions.draft_revision
WHERE area_versions.id = $1;

-- name: ListAreaVersions :many
SELECT area_versions.id, area_drafts.offset_x, area_drafts.offset_y,
       area_drafts.rotation_radians, area_versions.published_at
FROM area_versions
JOIN area_drafts ON area_drafts.revision = area_versions.draft_revision
ORDER BY area_versions.id DESC;

-- name: LockAreaPublications :exec
LOCK TABLE area_versions IN SHARE ROW EXCLUSIVE MODE;

-- name: PublishAreaDraft :one
WITH published AS (
    INSERT INTO area_versions (draft_revision)
    SELECT area_drafts.revision
    FROM area_drafts
    WHERE area_drafts.revision = $1
    RETURNING id, draft_revision, published_at
)
SELECT published.id, area_drafts.offset_x, area_drafts.offset_y,
       area_drafts.rotation_radians, published.published_at
FROM published
JOIN area_drafts ON area_drafts.revision = published.draft_revision;
