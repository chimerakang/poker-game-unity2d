-- 測試資料庫架構設計
-- 創建日期: 2025-01-25
-- 用途: 撲克遊戲測試資料管理

-- 創建測試專用架構
CREATE SCHEMA IF NOT EXISTS test_data;

-- 設置搜尋路徑
SET search_path = test_data, public;

-- =================
-- 測試用戶資料表
-- =================
CREATE TABLE IF NOT EXISTS test_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL DEFAULT 'test_hash_placeholder',
    tokens BIGINT DEFAULT 1000,
    xp INTEGER DEFAULT 0,
    level INTEGER DEFAULT 1,
    avatar_url VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    test_scenario VARCHAR(100) NOT NULL,
    is_bot BOOLEAN DEFAULT FALSE,
    bot_difficulty VARCHAR(20) DEFAULT 'medium'
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_users_scenario ON test_users(test_scenario);
CREATE INDEX IF NOT EXISTS idx_test_users_status ON test_users(status);
CREATE INDEX IF NOT EXISTS idx_test_users_tokens ON test_users(tokens);

-- =================
-- 測試遊戲桌資料表
-- =================
CREATE TABLE IF NOT EXISTS test_game_tables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    creator_id UUID NOT NULL,
    max_players INTEGER DEFAULT 6 CHECK (max_players BETWEEN 2 AND 10),
    current_players INTEGER DEFAULT 0,
    min_tokens BIGINT DEFAULT 100,
    big_blind BIGINT DEFAULT 20,
    small_blind BIGINT DEFAULT 10,
    status VARCHAR(20) DEFAULT 'waiting',
    game_type VARCHAR(30) DEFAULT 'texas_holdem',
    is_private BOOLEAN DEFAULT FALSE,
    password_hash VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    ended_at TIMESTAMP,
    test_scenario VARCHAR(100) NOT NULL,
    test_config JSONB
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_tables_scenario ON test_game_tables(test_scenario);
CREATE INDEX IF NOT EXISTS idx_test_tables_status ON test_game_tables(status);
CREATE INDEX IF NOT EXISTS idx_test_tables_creator ON test_game_tables(creator_id);

-- =================
-- 測試玩家遊戲桌關聯表
-- =================
CREATE TABLE IF NOT EXISTS test_table_players (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_id UUID NOT NULL REFERENCES test_game_tables(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES test_users(id) ON DELETE CASCADE,
    seat_position INTEGER NOT NULL CHECK (seat_position BETWEEN 0 AND 9),
    tokens_at_table BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    left_at TIMESTAMP,
    test_scenario VARCHAR(100) NOT NULL,
    UNIQUE(table_id, seat_position),
    UNIQUE(table_id, user_id)
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_table_players_scenario ON test_table_players(test_scenario);
CREATE INDEX IF NOT EXISTS idx_test_table_players_table ON test_table_players(table_id);
CREATE INDEX IF NOT EXISTS idx_test_table_players_user ON test_table_players(user_id);

-- =================
-- 測試遊戲狀態表
-- =================
CREATE TABLE IF NOT EXISTS test_game_states (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_id UUID NOT NULL REFERENCES test_game_tables(id) ON DELETE CASCADE,
    round_number INTEGER NOT NULL DEFAULT 1,
    phase VARCHAR(20) NOT NULL DEFAULT 'preflop',
    pot_amount BIGINT NOT NULL DEFAULT 0,
    community_cards JSONB,
    player_hands JSONB,
    betting_round INTEGER DEFAULT 1,
    current_player_index INTEGER,
    dealer_position INTEGER,
    small_blind_position INTEGER,
    big_blind_position INTEGER,
    last_action_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    test_scenario VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_game_states_table ON test_game_states(table_id);
CREATE INDEX IF NOT EXISTS idx_test_game_states_scenario ON test_game_states(test_scenario);
CREATE INDEX IF NOT EXISTS idx_test_game_states_phase ON test_game_states(phase);

-- =================
-- 測試動作歷史表
-- =================
CREATE TABLE IF NOT EXISTS test_game_actions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_id UUID NOT NULL REFERENCES test_game_tables(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES test_users(id) ON DELETE CASCADE,
    action_type VARCHAR(20) NOT NULL,
    amount BIGINT DEFAULT 0,
    cards JSONB,
    phase VARCHAR(20) NOT NULL,
    round_number INTEGER NOT NULL,
    sequence_number INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    test_scenario VARCHAR(100) NOT NULL
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_actions_table ON test_game_actions(table_id);
CREATE INDEX IF NOT EXISTS idx_test_actions_user ON test_game_actions(user_id);
CREATE INDEX IF NOT EXISTS idx_test_actions_scenario ON test_game_actions(test_scenario);
CREATE INDEX IF NOT EXISTS idx_test_actions_sequence ON test_game_actions(table_id, round_number, sequence_number);

-- =================
-- 測試會話管理表
-- =================
CREATE TABLE IF NOT EXISTS test_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_name VARCHAR(100) UNIQUE NOT NULL,
    scenario_type VARCHAR(50) NOT NULL,
    description TEXT,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    ended_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'running',
    test_results JSONB,
    performance_metrics JSONB,
    error_logs JSONB,
    metadata JSONB,
    created_by VARCHAR(50) DEFAULT 'test-system'
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_sessions_name ON test_sessions(session_name);
CREATE INDEX IF NOT EXISTS idx_test_sessions_status ON test_sessions(status);
CREATE INDEX IF NOT EXISTS idx_test_sessions_type ON test_sessions(scenario_type);

-- =================
-- 測試資料模板表
-- =================
CREATE TABLE IF NOT EXISTS test_data_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_name VARCHAR(100) UNIQUE NOT NULL,
    template_type VARCHAR(50) NOT NULL,
    description TEXT,
    template_data JSONB NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 創建索引
CREATE INDEX IF NOT EXISTS idx_test_templates_name ON test_data_templates(template_name);
CREATE INDEX IF NOT EXISTS idx_test_templates_type ON test_data_templates(template_type);
CREATE INDEX IF NOT EXISTS idx_test_templates_active ON test_data_templates(is_active);

-- =================
-- 觸發器函數
-- =================

-- 更新時間戳觸發器函數
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 為相關表添加更新時間戳觸發器
CREATE TRIGGER update_test_users_updated_at
    BEFORE UPDATE ON test_users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_test_templates_updated_at
    BEFORE UPDATE ON test_data_templates
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =================
-- 測試資料清理函數
-- =================

-- 根據場景清理測試資料
CREATE OR REPLACE FUNCTION cleanup_test_scenario(scenario_name VARCHAR(100))
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER := 0;
    temp_count INTEGER;
BEGIN
    -- 清理動作歷史
    DELETE FROM test_game_actions WHERE test_scenario = scenario_name;
    GET DIAGNOSTICS temp_count = ROW_COUNT;
    deleted_count := deleted_count + temp_count;

    -- 清理遊戲狀態
    DELETE FROM test_game_states WHERE test_scenario = scenario_name;
    GET DIAGNOSTICS temp_count = ROW_COUNT;
    deleted_count := deleted_count + temp_count;

    -- 清理玩家桌子關聯
    DELETE FROM test_table_players WHERE test_scenario = scenario_name;
    GET DIAGNOSTICS temp_count = ROW_COUNT;
    deleted_count := deleted_count + temp_count;

    -- 清理遊戲桌
    DELETE FROM test_game_tables WHERE test_scenario = scenario_name;
    GET DIAGNOSTICS temp_count = ROW_COUNT;
    deleted_count := deleted_count + temp_count;

    -- 清理用戶（最後清理，因為有外鍵依賴）
    DELETE FROM test_users WHERE test_scenario = scenario_name;
    GET DIAGNOSTICS temp_count = ROW_COUNT;
    deleted_count := deleted_count + temp_count;

    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- 清理過期測試會話
CREATE OR REPLACE FUNCTION cleanup_expired_test_sessions(hours_old INTEGER DEFAULT 24)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER := 0;
    cutoff_time TIMESTAMP;
BEGIN
    cutoff_time := CURRENT_TIMESTAMP - INTERVAL '1 hour' * hours_old;

    -- 標記過期會話為已結束
    UPDATE test_sessions
    SET status = 'expired', ended_at = CURRENT_TIMESTAMP
    WHERE started_at < cutoff_time AND status = 'running';

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- =================
-- 測試資料生成函數
-- =================

-- 生成測試用戶
CREATE OR REPLACE FUNCTION create_test_user(
    p_username VARCHAR(50),
    p_email VARCHAR(100),
    p_tokens BIGINT DEFAULT 1000,
    p_scenario VARCHAR(100) DEFAULT 'default',
    p_is_bot BOOLEAN DEFAULT FALSE
)
RETURNS UUID AS $$
DECLARE
    user_id UUID;
BEGIN
    INSERT INTO test_users (
        username,
        email,
        tokens,
        test_scenario,
        is_bot,
        password_hash
    ) VALUES (
        p_username,
        p_email,
        p_tokens,
        p_scenario,
        p_is_bot,
        'test_hash_' || p_username
    ) RETURNING id INTO user_id;

    RETURN user_id;
END;
$$ LANGUAGE plpgsql;

-- 生成測試遊戲桌
CREATE OR REPLACE FUNCTION create_test_game_table(
    p_name VARCHAR(100),
    p_creator_id UUID,
    p_max_players INTEGER DEFAULT 6,
    p_min_tokens BIGINT DEFAULT 100,
    p_scenario VARCHAR(100) DEFAULT 'default'
)
RETURNS UUID AS $$
DECLARE
    table_id UUID;
BEGIN
    INSERT INTO test_game_tables (
        name,
        creator_id,
        max_players,
        min_tokens,
        test_scenario
    ) VALUES (
        p_name,
        p_creator_id,
        p_max_players,
        p_min_tokens,
        p_scenario
    ) RETURNING id INTO table_id;

    RETURN table_id;
END;
$$ LANGUAGE plpgsql;

-- =================
-- 預定義測試資料模板
-- =================

-- 插入基本測試模板
INSERT INTO test_data_templates (template_name, template_type, description, template_data) VALUES
('basic_user', 'user', '基本測試用戶模板', '{
    "username": "test_user_{id}",
    "email": "test{id}@example.com",
    "tokens": 1000,
    "xp": 0,
    "level": 1
}'::jsonb),

('high_roller', 'user', '高額玩家模板', '{
    "username": "highroller_{id}",
    "email": "vip{id}@example.com",
    "tokens": 100000,
    "xp": 5000,
    "level": 10
}'::jsonb),

('beginner', 'user', '新手玩家模板', '{
    "username": "newbie_{id}",
    "email": "newbie{id}@example.com",
    "tokens": 500,
    "xp": 0,
    "level": 1
}'::jsonb),

('standard_table', 'table', '標準遊戲桌模板', '{
    "name": "Test Table {id}",
    "max_players": 6,
    "min_tokens": 100,
    "big_blind": 20,
    "small_blind": 10,
    "game_type": "texas_holdem"
}'::jsonb),

('high_stakes', 'table', '高額遊戲桌模板', '{
    "name": "High Stakes {id}",
    "max_players": 6,
    "min_tokens": 10000,
    "big_blind": 1000,
    "small_blind": 500,
    "game_type": "texas_holdem"
}'::jsonb),

('tournament', 'table', '錦標賽桌模板', '{
    "name": "Tournament {id}",
    "max_players": 10,
    "min_tokens": 1000,
    "big_blind": 50,
    "small_blind": 25,
    "game_type": "tournament"
}'::jsonb)

ON CONFLICT (template_name) DO NOTHING;

-- =================
-- 視圖定義
-- =================

-- 測試會話摘要視圖
CREATE OR REPLACE VIEW test_session_summary AS
SELECT
    ts.id,
    ts.session_name,
    ts.scenario_type,
    ts.status,
    ts.started_at,
    ts.ended_at,
    COALESCE(ts.ended_at, CURRENT_TIMESTAMP) - ts.started_at as duration,
    (SELECT COUNT(*) FROM test_users WHERE test_scenario = ts.session_name) as user_count,
    (SELECT COUNT(*) FROM test_game_tables WHERE test_scenario = ts.session_name) as table_count,
    (SELECT COUNT(*) FROM test_game_actions WHERE test_scenario = ts.session_name) as action_count,
    ts.test_results,
    ts.performance_metrics
FROM test_sessions ts;

-- 活躍測試場景視圖
CREATE OR REPLACE VIEW active_test_scenarios AS
SELECT
    test_scenario,
    COUNT(DISTINCT id) as user_count,
    MIN(created_at) as first_created,
    MAX(created_at) as last_created,
    SUM(tokens) as total_tokens
FROM test_users
GROUP BY test_scenario
HAVING COUNT(*) > 0
ORDER BY last_created DESC;

-- 遊戲桌狀態視圖
CREATE OR REPLACE VIEW test_table_status AS
SELECT
    tgt.id,
    tgt.name,
    tgt.test_scenario,
    tgt.status,
    tgt.current_players,
    tgt.max_players,
    tgt.created_at,
    COALESCE(
        (SELECT COUNT(*) FROM test_table_players ttp WHERE ttp.table_id = tgt.id AND ttp.status = 'active'),
        0
    ) as actual_player_count
FROM test_game_tables tgt;

-- =================
-- 權限設置
-- =================

-- 創建測試用戶角色
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'test_user') THEN
        CREATE ROLE test_user LOGIN PASSWORD 'test_password';
    END IF;
END
$$;

-- 授予測試用戶權限
GRANT USAGE ON SCHEMA test_data TO test_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA test_data TO test_user;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA test_data TO test_user;
GRANT SELECT ON ALL VIEWS IN SCHEMA test_data TO test_user;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA test_data TO test_user;

-- =================
-- 資料完整性檢查
-- =================

-- 檢查測試資料一致性的函數
CREATE OR REPLACE FUNCTION validate_test_data_integrity(scenario_name VARCHAR(100) DEFAULT NULL)
RETURNS TABLE(
    check_name VARCHAR(100),
    status VARCHAR(20),
    message TEXT,
    affected_count INTEGER
) AS $$
BEGIN
    -- 檢查桌子玩家數量一致性
    RETURN QUERY
    SELECT
        'table_player_count'::VARCHAR(100) as check_name,
        CASE WHEN COUNT(*) = 0 THEN 'PASS' ELSE 'FAIL' END::VARCHAR(20) as status,
        'Tables with inconsistent player counts'::TEXT as message,
        COUNT(*)::INTEGER as affected_count
    FROM (
        SELECT tgt.id
        FROM test_game_tables tgt
        LEFT JOIN test_table_players ttp ON tgt.id = ttp.table_id AND ttp.status = 'active'
        WHERE (scenario_name IS NULL OR tgt.test_scenario = scenario_name)
        GROUP BY tgt.id, tgt.current_players
        HAVING COUNT(ttp.id) != tgt.current_players
    ) inconsistent_tables;

    -- 檢查孤立的玩家記錄
    RETURN QUERY
    SELECT
        'orphaned_players'::VARCHAR(100) as check_name,
        CASE WHEN COUNT(*) = 0 THEN 'PASS' ELSE 'WARNING' END::VARCHAR(20) as status,
        'Table players without corresponding users'::TEXT as message,
        COUNT(*)::INTEGER as affected_count
    FROM test_table_players ttp
    LEFT JOIN test_users tu ON ttp.user_id = tu.id
    WHERE tu.id IS NULL
    AND (scenario_name IS NULL OR ttp.test_scenario = scenario_name);

    -- 檢查重複的座位分配
    RETURN QUERY
    SELECT
        'duplicate_seats'::VARCHAR(100) as check_name,
        CASE WHEN COUNT(*) = 0 THEN 'PASS' ELSE 'FAIL' END::VARCHAR(20) as status,
        'Tables with duplicate seat assignments'::TEXT as message,
        COUNT(*)::INTEGER as affected_count
    FROM (
        SELECT table_id, seat_position
        FROM test_table_players ttp
        WHERE ttp.status = 'active'
        AND (scenario_name IS NULL OR ttp.test_scenario = scenario_name)
        GROUP BY table_id, seat_position
        HAVING COUNT(*) > 1
    ) duplicate_seats;

END;
$$ LANGUAGE plpgsql;

-- =================
-- 初始化完成
-- =================

-- 記錄架構創建時間
INSERT INTO test_data_templates (template_name, template_type, description, template_data) VALUES
('schema_info', 'system', '測試資料庫架構資訊', json_build_object(
    'created_at', CURRENT_TIMESTAMP,
    'version', '1.0.0',
    'description', 'Poker Game Test Database Schema',
    'tables_created', ARRAY[
        'test_users',
        'test_game_tables',
        'test_table_players',
        'test_game_states',
        'test_game_actions',
        'test_sessions',
        'test_data_templates'
    ]
)::jsonb)
ON CONFLICT (template_name) DO UPDATE SET
    template_data = EXCLUDED.template_data,
    updated_at = CURRENT_TIMESTAMP;

-- 重置搜尋路徑
SET search_path = public;