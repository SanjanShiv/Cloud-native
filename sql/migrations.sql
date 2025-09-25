-- users table (very minimal)
CREATE TABLE IF NOT EXISTS users (
  id SERIAL PRIMARY KEY,
  username TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- jobs/results (optional)
CREATE TABLE IF NOT EXISTS jobs (
  id UUID PRIMARY KEY,
  type TEXT NOT NULL,
  payload JSONB,
  status TEXT NOT NULL DEFAULT 'queued',
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS job_results (
  id UUID PRIMARY KEY,
  job_id UUID REFERENCES jobs(id),
  result JSONB,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- sample seed (use proper password hashing)
INSERT INTO users (username, password_hash)
VALUES ('admin', 'password') ON CONFLICT DO NOTHING;
