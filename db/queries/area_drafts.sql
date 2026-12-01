-- name: GetLatestAreaDraft :one
SELECT revision, offset_x, offset_y, rotation_radians
FROM area_drafts
ORDER BY revision DESC
LIMIT 1;

-- name: SaveAreaDraft :one
INSERT INTO area_drafts (revision, offset_x, offset_y, rotation_radians)
SELECT latest.revision + 1,
       sqlc.arg(offset_x)::double precision,
       sqlc.arg(offset_y)::double precision,
       sqlc.arg(rotation_radians)::double precision
FROM (
    SELECT revision
    FROM area_drafts
    ORDER BY revision DESC
    LIMIT 1
) AS latest
WHERE latest.revision = sqlc.arg(expected_revision)::bigint
ON CONFLICT (revision) DO NOTHING
RETURNING revision, offset_x, offset_y, rotation_radians;
