-- +goose Up
-- +goose StatementBegin
CREATE TABLE services (
    id SERIAL PRIMARY KEY,
    service_name TEXT NOT NULL,
    service_code TEXT UNIQUE NOT NULL,
    product TEXT,
    description TEXT,
    category TEXT,
    sla_type TEXT,
    service_owner TEXT,
    status TEXT,
    dependencies TEXT[],
    request_procedure TEXT,
    updates TEXT,
    organization TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT NULL
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    position TEXT,
    role TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT NULL
);

CREATE TABLE change_requests (
    id SERIAL PRIMARY KEY,
    change_title TEXT NOT NULL,
    organization TEXT,
    product TEXT,
    service_id INTEGER REFERENCES services(id),
    requestor_name TEXT,
    requestor_contact TEXT,
    requestor_organization TEXT,
    description TEXT,
    justification TEXT,
    attachment TEXT,
    risk_description TEXT,
    risk_level TEXT,
    impact_description TEXT,
    impacted_services INTEGER[],
    approvers TEXT[],
    approve_message TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT NULL
);

CREATE TABLE notifications (
    id SERIAL PRIMARY KEY,
    message TEXT NOT NULL,
    type TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    user_id INTEGER REFERENCES users(id)
);

CREATE TABLE change_request_comments (
    id SERIAL PRIMARY KEY,
    change_request_id INTEGER REFERENCES change_requests(id),
    user_id INTEGER REFERENCES users(id),
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS change_requests;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS services;
-- +goose StatementEnd
