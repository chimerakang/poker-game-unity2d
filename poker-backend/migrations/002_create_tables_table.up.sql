-- Create tables table for poker tables
CREATE TABLE tables (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    owner_id UUID REFERENCES users(id) ON DELETE CASCADE,
    max_players INTEGER DEFAULT 6 CHECK (max_players >= 2 AND max_players <= 10),
    small_blind INTEGER NOT NULL CHECK (small_blind > 0),
    big_blind INTEGER NOT NULL CHECK (big_blind > small_blind),
    min_buy_in INTEGER NOT NULL CHECK (min_buy_in > 0),
    max_buy_in INTEGER NOT NULL CHECK (max_buy_in >= min_buy_in),
    game_mode VARCHAR(20) DEFAULT 'NO_BOTS' CHECK (game_mode IN ('NO_BOTS', 'WITH_BOTS', 'MIXED')),
    is_active BOOLEAN DEFAULT true,
    is_private BOOLEAN DEFAULT false,
    password_hash VARCHAR(255), -- for private tables
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create game history table
CREATE TABLE game_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_id UUID REFERENCES tables(id) ON DELETE CASCADE,
    winner_id UUID REFERENCES users(id),
    pot_size INTEGER NOT NULL,
    community_cards JSONB,
    player_hands JSONB,
    game_duration INTEGER, -- in seconds
    ended_at TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create player actions history table
CREATE TABLE player_actions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    game_id UUID REFERENCES game_history(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    action_type VARCHAR(20) NOT NULL CHECK (action_type IN ('FOLD', 'CHECK', 'CALL', 'RAISE', 'ALL_IN')),
    amount INTEGER DEFAULT 0,
    round_phase VARCHAR(20) NOT NULL CHECK (round_phase IN ('PRE_FLOP', 'FLOP', 'TURN', 'RIVER')),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes
CREATE INDEX idx_tables_owner_id ON tables(owner_id);
CREATE INDEX idx_tables_is_active ON tables(is_active);
CREATE INDEX idx_game_history_table_id ON game_history(table_id);
CREATE INDEX idx_game_history_created_at ON game_history(created_at);
CREATE INDEX idx_player_actions_game_id ON player_actions(game_id);
CREATE INDEX idx_player_actions_user_id ON player_actions(user_id);