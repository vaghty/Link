-- name: CheckOwner :one
SELECT true AS allowed FROM businesses WHERE id=$1 AND owner_id=$2;

-- name: CheckPermission :one
SELECT true AS allowed FROM admin_rights WHERE actor=$1 AND permission=$2 FOR SHARE;

-- name: Permissions :one
SELECT string_agg(permission, ',' ORDER BY permission)::text AS permissions
FROM admin_rights WHERE actor=$1;
