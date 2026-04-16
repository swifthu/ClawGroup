-- Tasks table
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    description TEXT NOT NULL,
    initiator TEXT NOT NULL,
    initiator_type TEXT NOT NULL, -- "human" or "bot"
    assignee TEXT NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending', -- pending, in_progress, review, done, blocked
    verification_strategy TEXT NOT NULL, -- "simple" or "criteria"
    completion_criteria TEXT,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    deadline INTEGER,
    priority TEXT, -- "high", "medium", "low"
    parent_task_id TEXT,
    retry_count INTEGER DEFAULT 0,
    error_message TEXT,
    labels TEXT, -- JSON array
    estimated_duration TEXT,
    terminal_summary TEXT,
    FOREIGN KEY (parent_task_id) REFERENCES tasks(id)
);

-- Task comments table
CREATE TABLE IF NOT EXISTS task_comments (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    author TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    parent_comment_id TEXT,
    FOREIGN KEY (task_id) REFERENCES tasks(id),
    FOREIGN KEY (parent_comment_id) REFERENCES task_comments(id)
);

-- Task delegation chain
CREATE TABLE IF NOT EXISTS task_delegation_chain (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    from_agent TEXT NOT NULL,
    to_agent TEXT NOT NULL,
    delegated_at INTEGER NOT NULL,
    reason TEXT,
    FOREIGN KEY (task_id) REFERENCES tasks(id)
);

-- Agent status table
CREATE TABLE IF NOT EXISTS agent_status (
    agent_id TEXT PRIMARY KEY,
    name TEXT,
    state TEXT NOT NULL, -- idle, busy, offline
    current_task TEXT,
    queue_length INTEGER DEFAULT 0,
    last_active_at INTEGER,
    capabilities TEXT, -- JSON array
    manual_capabilities TEXT -- JSON array, takes priority
);

-- Coordinator state for crash recovery
CREATE TABLE IF NOT EXISTS coordinator_state (
    task_id TEXT PRIMARY KEY,
    verification_count INTEGER DEFAULT 0,
    started_at INTEGER NOT NULL,
    status TEXT NOT NULL, -- "pending_llm", "verified", "failed"
    FOREIGN KEY (task_id) REFERENCES tasks(id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_tasks_state ON tasks(state);
CREATE INDEX IF NOT EXISTS idx_tasks_assignee ON tasks(assignee);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_task_comments_task_id ON task_comments(task_id);
CREATE INDEX IF NOT EXISTS idx_delegation_chain_task_id ON task_delegation_chain(task_id);

-- Enable WAL mode and concurrency
PRAGMA journal_mode=WAL;
PRAGMA busy_timeout=5000;
PRAGMA synchronous=NORMAL;
