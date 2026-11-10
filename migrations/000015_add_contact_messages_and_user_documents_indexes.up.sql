CREATE INDEX idx_contact_messages_user_id
ON contact_messages(user_id);

CREATE INDEX idx_contact_messages_status
ON contact_messages(status);

CREATE INDEX idx_user_documents_user_id
ON user_documents(user_id);