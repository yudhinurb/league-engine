DROP TRIGGER IF EXISTS set_matches_timestamp ON matches;
DROP TABLE IF EXISTS matches;
DROP TRIGGER IF EXISTS set_teams_timestamp ON teams;
DROP TABLE IF EXISTS teams;
DROP TRIGGER IF EXISTS set_leagues_timestamp ON leagues;
DROP TABLE IF EXISTS leagues;
DROP FUNCTION IF EXISTS trigger_set_timestamp();
DROP EXTENSION IF EXISTS "uuid-ossp";
