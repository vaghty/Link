-- +goose Up
SET LOCAL search_path=link,public;
-- The runtime role is granted SELECT only. Existing development databases
-- remain synthetic. Never promote their data by changing this marker.
CREATE TABLE deployment_guard (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 environment text NOT NULL CHECK(environment IN ('synthetic','staging','production'))
);
INSERT INTO deployment_guard(environment) VALUES ('synthetic');
-- +goose Down
SET LOCAL search_path=link,public;
DROP TABLE deployment_guard;
