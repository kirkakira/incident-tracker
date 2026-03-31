CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL CHECK (role IN ('admin','employee','operator'))
);

INSERT INTO users (name, role) VALUES 
('Администратор', 'admin'),
('Иван Петров', 'employee'),
('Мария Сидорова', 'operator');

CREATE TABLE incidents (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'new' CHECK (status IN ('new','in_progress','resolved','closed')),
    priority VARCHAR(50) NOT NULL CHECK (priority IN ('low','medium','high')),
    created_by INT REFERENCES users(id) ON DELETE SET NULL,
    assignee_id INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_incidents_status_priority_created ON incidents(status, priority, created_at);
CREATE INDEX idx_incidents_assignee_status ON incidents(assignee_id, status);

CREATE TABLE incident_comments (
    id SERIAL PRIMARY KEY,
    incident_id INT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    user_id INT REFERENCES users(id) ON DELETE SET NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_comments_incident_created ON incident_comments(incident_id, created_at);