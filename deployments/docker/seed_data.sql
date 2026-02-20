-- Seed Data for Remake Form Builder
-- Run this after the database is initialized

-- Insert sample forms
INSERT INTO forms (id, name, table_name, description, version, status, is_multi_step, steps, fields, settings, workflow, created_by, updated_by, created_at, updated_at, published_at)
VALUES 
(
    'form_contact_001',
    'Contact Form',
    'form_contact',
    'Get in touch with our team',
    '1.0.0',
    'FORM_STATUS_PUBLISHED',
    false,
    '[]',
    '[
        {"id": "f1", "name": "fullname", "label": "Full Name", "type": "FIELD_TYPE_TEXT", "required": true, "order": 1, "max_length": 100},
        {"id": "f2", "name": "email", "label": "Email Address", "type": "FIELD_TYPE_EMAIL", "required": true, "order": 2},
        {"id": "f3", "name": "phone", "label": "Phone Number", "type": "FIELD_TYPE_PHONE", "required": false, "order": 3},
        {"id": "f4", "name": "subject", "label": "Subject", "type": "FIELD_TYPE_SELECT", "required": true, "order": 4, "options": ["General Inquiry", "Technical Support", "Sales Question", "Billing Issue"]},
        {"id": "f5", "name": "message", "label": "Message", "type": "FIELD_TYPE_TEXTAREA", "required": true, "order": 5}
    ]',
    '{"show_progress_bar": "false", "auto_save": "true"}',
    '{}',
    'system',
    'system',
    NOW(),
    NOW(),
    NOW()
),
(
    'form_event_002',
    'Event Registration',
    'form_event_registration',
    'Register for our upcoming conference',
    '1.0.0',
    'FORM_STATUS_PUBLISHED',
    true,
    '[
        {"id": "s1", "title": "Personal Information", "order": 1, "fields": []},
        {"id": "s2", "title": "Event Selection", "order": 2, "fields": []},
        {"id": "s3", "title": "Payment", "order": 3, "fields": []}
    ]',
    '[
        {"id": "f1", "name": "first_name", "label": "First Name", "type": "FIELD_TYPE_TEXT", "required": true, "order": 1},
        {"id": "f2", "name": "last_name", "label": "Last Name", "type": "FIELD_TYPE_TEXT", "required": true, "order": 2},
        {"id": "f3", "name": "email", "label": "Email", "type": "FIELD_TYPE_EMAIL", "required": true, "order": 3},
        {"id": "f4", "name": "company", "label": "Company", "type": "FIELD_TYPE_TEXT", "required": false, "order": 4},
        {"id": "f5", "name": "sessions", "label": "Select Sessions", "type": "FIELD_TYPE_MULTI_SELECT", "required": true, "order": 5, "options": ["Keynote", "Workshop A", "Workshop B", "Panel", "Networking"]},
        {"id": "f6", "name": "meal_preference", "label": "Meal Preference", "type": "FIELD_TYPE_SELECT", "required": true, "order": 6, "options": ["Regular", "Vegetarian", "Vegan", "Gluten-Free"]}
    ]',
    '{"show_progress_bar": "true", "allow_backwards": "true"}',
    '{}',
    'system',
    'system',
    NOW(),
    NOW(),
    NOW()
),
(
    'form_feedback_003',
    'Customer Feedback',
    'form_customer_feedback',
    'Help us improve by sharing your feedback',
    '1.0.0',
    'FORM_STATUS_PUBLISHED',
    false,
    '[]',
    '[
        {"id": "f1", "name": "order_number", "label": "Order Number", "type": "FIELD_TYPE_TEXT", "required": true, "order": 1},
        {"id": "f2", "name": "email", "label": "Email", "type": "FIELD_TYPE_EMAIL", "required": true, "order": 2},
        {"id": "f3", "name": "overall_satisfaction", "label": "Overall Satisfaction", "type": "FIELD_TYPE_SELECT", "required": true, "order": 3, "options": ["Very Satisfied", "Satisfied", "Neutral", "Dissatisfied", "Very Dissatisfied"]},
        {"id": "f4", "name": "product_quality", "label": "Product Quality", "type": "FIELD_TYPE_RADIO", "required": true, "order": 4, "options": ["1", "2", "3", "4", "5"]},
        {"id": "f5", "name": "recommend_friend", "label": "Recommend to Friend", "type": "FIELD_TYPE_RADIO", "required": true, "order": 5, "options": ["Yes", "No", "Maybe"]}
    ]',
    '{"show_progress_bar": "false"}',
    '{}',
    'system',
    'system',
    NOW(),
    NOW(),
    NOW()
);

-- Insert sample submissions
INSERT INTO submissions (id, form_id, form_name, status, current_step, data, workflow_state_id, submitted_by, assigned_to, submitted_at, updated_at, completed_at)
VALUES 
(
    'sub_001',
    'form_contact_001',
    'Contact Form',
    'SUBMISSION_STATUS_SUBMITTED',
    0,
    '{"fullname": "John Doe", "email": "john.doe@example.com", "phone": "+1 555-123-4567", "subject": "Technical Support", "message": "I need help with CSV export feature"}',
    NULL,
    'john.doe@example.com',
    NULL,
    NOW() - INTERVAL '5 days',
    NOW() - INTERVAL '5 days',
    NULL
),
(
    'sub_002',
    'form_contact_001',
    'Contact Form',
    'SUBMISSION_STATUS_SUBMITTED',
    0,
    '{"fullname": "Jane Smith", "email": "jane@example.com", "phone": "+1 555-987-6543", "subject": "Sales Question", "message": "Interested in enterprise plan pricing"}',
    NULL,
    'jane@example.com',
    NULL,
    NOW() - INTERVAL '4 days',
    NOW() - INTERVAL '4 days',
    NULL
),
(
    'sub_003',
    'form_contact_001',
    'Contact Form',
    'SUBMISSION_STATUS_IN_REVIEW',
    0,
    '{"fullname": "Bob Johnson", "email": "bob@example.com", "subject": "Billing Issue", "message": "I was charged twice"}',
    NULL,
    'bob@example.com',
    'support_team',
    NOW() - INTERVAL '3 days',
    NOW() - INTERVAL '2 days',
    NULL
),
(
    'sub_004',
    'form_contact_001',
    'Contact Form',
    'SUBMISSION_STATUS_APPROVED',
    0,
    '{"fullname": "Alice Williams", "email": "alice@example.com", "subject": "General Inquiry", "message": "Do you offer educational discounts?"}',
    NULL,
    'alice@example.com',
    'sales_team',
    NOW() - INTERVAL '2 days',
    NOW() - INTERVAL '1 day',
    NOW() - INTERVAL '1 day'
),
(
    'sub_005',
    'form_event_002',
    'Event Registration',
    'SUBMISSION_STATUS_SUBMITTED',
    2,
    '{"first_name": "Michael", "last_name": "Brown", "email": "michael@example.com", "company": "Tech Corp", "sessions": ["Keynote", "Workshop A"], "meal_preference": "Vegetarian"}',
    NULL,
    'michael@example.com',
    NULL,
    NOW() - INTERVAL '6 days',
    NOW() - INTERVAL '6 days',
    NULL
),
(
    'sub_006',
    'form_event_002',
    'Event Registration',
    'SUBMISSION_STATUS_APPROVED',
    3,
    '{"first_name": "Sarah", "last_name": "Davis", "email": "sarah@example.com", "company": "Innovation Inc", "sessions": ["Keynote", "Panel", "Networking"], "meal_preference": "Regular"}',
    NULL,
    'sarah@example.com',
    'event_team',
    NOW() - INTERVAL '5 days',
    NOW() - INTERVAL '4 days',
    NOW() - INTERVAL '4 days'
),
(
    'sub_007',
    'form_feedback_003',
    'Customer Feedback',
    'SUBMISSION_STATUS_COMPLETED',
    0,
    '{"order_number": "ORD123456789", "email": "customer@example.com", "overall_satisfaction": "Very Satisfied", "product_quality": "5", "recommend_friend": "Yes"}',
    NULL,
    'customer@example.com',
    NULL,
    NOW() - INTERVAL '7 days',
    NOW() - INTERVAL '7 days',
    NOW() - INTERVAL '7 days'
),
(
    'sub_008',
    'form_feedback_003',
    'Customer Feedback',
    'SUBMISSION_STATUS_COMPLETED',
    0,
    '{"order_number": "ORD987654321", "email": "buyer@example.com", "overall_satisfaction": "Satisfied", "product_quality": "4", "recommend_friend": "Yes"}',
    NULL,
    'buyer@example.com',
    NULL,
    NOW() - INTERVAL '6 days',
    NOW() - INTERVAL '6 days',
    NOW() - INTERVAL '6 days'
);

-- Insert sample reports
INSERT INTO reports (id, name, description, type, form_id, form_ids, config, schedule, is_active, created_by, created_at, updated_at)
VALUES 
(
    'report_001',
    'Contact Form Submissions',
    'All contact form submissions grid view',
    'REPORT_TYPE_DETAILED',
    'form_contact_001',
    '[]',
    '{"fields": ["fullname", "email", "subject", "submitted_at"], "filters": [], "sort": {"field": "submitted_at", "direction": "desc"}, "limit": 100}',
    '{"enabled": false}',
    true,
    'system',
    NOW(),
    NOW()
),
(
    'report_002',
    'Submissions by Subject',
    'Bar chart showing submissions grouped by subject',
    'REPORT_TYPE_SUMMARY',
    'form_contact_001',
    '[]',
    '{"fields": ["subject"], "group_by": [{"field": "subject"}], "chart": {"type": "bar", "x_field": "subject", "y_fields": ["id"]}}',
    '{"enabled": false}',
    true,
    'system',
    NOW(),
    NOW()
),
(
    'report_003',
    'Event Registrations',
    'All event registration submissions',
    'REPORT_TYPE_DETAILED',
    'form_event_002',
    '[]',
    '{"fields": ["first_name", "last_name", "email", "company", "sessions", "submitted_at"], "filters": [], "sort": {"field": "submitted_at", "direction": "desc"}, "limit": 50}',
    '{"enabled": false}',
    true,
    'system',
    NOW(),
    NOW()
),
(
    'report_004',
    'Customer Satisfaction Trends',
    'Monthly customer satisfaction trends',
    'REPORT_TYPE_TREND',
    'form_feedback_003',
    '[]',
    '{"fields": ["overall_satisfaction", "submitted_at"], "group_by": [{"field": "submitted_at", "date_interval": "month"}], "chart": {"type": "line", "x_field": "submitted_at", "y_fields": ["overall_satisfaction"]}}',
    '{"enabled": true, "frequency": "weekly", "recipients": ["manager@example.com"]}',
    true,
    'system',
    NOW(),
    NOW()
);

-- Insert sample dashboards
INSERT INTO dashboards (id, name, description, widgets, created_by, created_at, updated_at)
VALUES 
(
    'dashboard_001',
    'Overview Dashboard',
    'Main dashboard with key metrics',
    '[
        {"id": "w1", "name": "Total Submissions", "type": "stat", "form_id": "form_contact_001", "config": {"title": "Total Submissions", "fields": ["id"]}, "position": 1},
        {"id": "w2", "name": "Submissions by Status", "type": "chart", "form_id": "form_contact_001", "config": {"title": "By Status", "chart_type": "pie"}, "position": 2},
        {"id": "w3", "name": "Recent Submissions", "type": "table", "form_id": "form_contact_001", "config": {"title": "Recent", "fields": ["fullname", "email", "status", "submitted_at"]}, "position": 3}
    ]',
    'system',
    NOW(),
    NOW()
),
(
    'dashboard_002',
    'Event Dashboard',
    'Event registration metrics',
    '[
        {"id": "w1", "name": "Total Registrations", "type": "stat", "form_id": "form_event_002", "config": {"title": "Registrations", "fields": ["id"]}, "position": 1},
        {"id": "w2", "name": "Meal Preferences", "type": "chart", "form_id": "form_event_002", "config": {"title": "Meals", "chart_type": "donut"}, "position": 2}
    ]',
    'system',
    NOW(),
    NOW()
);

-- Note: Physical form tables are created when forms are published
-- These would be created automatically by the Form Service
