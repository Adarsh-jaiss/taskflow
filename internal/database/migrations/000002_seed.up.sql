-- Seed data for Taskflow
-- Passwords hashed with bcrypt cost 12 (matching Go's bcrypt.GenerateFromPassword)
-- Test credentials:
-- aj@example.com : securepassword123
-- bob@example.com : securepass456
-- charlie@example.com : mypassword789
-- diana@example.com : dianapass2026
-- eve@example.com : evepass2026

-- Insert sample users
INSERT INTO users (id, name, email, password) VALUES
    ('2103b033-c935-4181-bc4e-9a9d8080bac1', 'Adarsh Jaiswal', 'aj@example.com', '$2a$12$rYqTPIzRmof91yjlwaR0IOUlmQeFKQOQkMNZh26y4ucfPo6RQr0je'),
    ('00f8ec22-1687-47cf-96d4-0c5cf82b7645', 'Bob Smith', 'bob@example.com', '$2b$12$FUXdVAkiUxYeZLWJruikz.nXYkF/OFNhFfuub/ZVrRQ2JjhLJD4WG'),
    ('c51349c5-61ca-4593-b393-3c1ceee8ac9d', 'Charlie Brown', 'charlie@example.com', '$2b$12$.5F6S6hVCyJC10G6zMAfA.WI9nfli3ssChTNmw3FuRK1F.iyiBUwK'),
    ('cb43c020-db97-409a-9f07-bbf62584cffc', 'Diana Prince', 'diana@example.com', '$2b$12$GsqBYZj45x.VEhO17xxoF.7WeYamErEw.C0USGQSEXf4AmtV9.7ha'),
    ('703ad525-3074-46d2-80b5-51c70223baab', 'Eve Wilson', 'eve@example.com', '$2b$12$4CG9Chs35vAclwwRc7pIi.9fT7UmRCEL0RS9OePVrVZrmdxABLsie');

-- Insert sample projects
INSERT INTO projects (id, name, description, owner_id) VALUES
    ('40b75c1b-94ae-4118-8ccf-a5a59f860f2f', 'Website Redesign', 'Complete overhaul of company website', '2103b033-c935-4181-bc4e-9a9d8080bac1'),
    ('e2c3bb0d-fec2-45b7-ab71-4205134fcffd', 'Mobile App Development', 'Build new iOS and Android app for customer engagement', '2103b033-c935-4181-bc4e-9a9d8080bac1'),
    ('1fc891f1-2b67-4f7b-9b0b-5e5f11c29bc5', 'Database Migration', 'Migrate from legacy system to modern database', '00f8ec22-1687-47cf-96d4-0c5cf82b7645'),
    ('3f2ccece-b7a3-4daf-be41-b81a6aabcb7a', 'API Integration', 'Integrate third-party payment and analytics APIs', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d'),
    ('1023042e-e6e8-4e72-ab53-f56ccb879512', 'Security Audit', 'Comprehensive security review and penetration testing', '00f8ec22-1687-47cf-96d4-0c5cf82b7645');

-- Insert sample tasks
INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, created_by, due_date) VALUES
    -- Website Redesign tasks
    ('0e0d888e-f8d1-4f93-9852-a30033081ec4', 'Design mockups', 'Create high-fidelity UI mockups for new website', 'done', 'high', '40b75c1b-94ae-4118-8ccf-a5a59f860f2f', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-04-20'),
    ('6d6056fd-41bd-4353-82c6-b210e823f703', 'Frontend development', 'Implement responsive HTML/CSS/JS', 'in_progress', 'high', '40b75c1b-94ae-4118-8ccf-a5a59f860f2f', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-05-15'),
    ('1dc17aa0-241c-4651-b96b-f509acdc57b6', 'Backend API updates', 'Update API endpoints for new design', 'todo', 'medium', '40b75c1b-94ae-4118-8ccf-a5a59f860f2f', 'cb43c020-db97-409a-9f07-bbf62584cffc', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-05-20'),
    ('5ccbadac-1771-4ef1-af6f-acd25239db9d', 'Testing and QA', 'Comprehensive testing across browsers', 'todo', 'high', '40b75c1b-94ae-4118-8ccf-a5a59f860f2f', '703ad525-3074-46d2-80b5-51c70223baab', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-05-25'),
    
    -- Mobile App Development tasks
    ('5a6ea546-f74b-49ed-b2b1-dd16399ed3d4', 'Requirements gathering', 'Collect and document all app requirements', 'done', 'high', 'e2c3bb0d-fec2-45b7-ab71-4205134fcffd', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-04-15'),
    ('15cf1e93-da31-4d7c-a04e-0b6d6e296a8c', 'iOS development', 'Develop iOS app using Swift', 'in_progress', 'high', 'e2c3bb0d-fec2-45b7-ab71-4205134fcffd', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-06-30'),
    ('2ed40bba-e19f-48dd-b508-a0df1f5f0aaa', 'Android development', 'Develop Android app using Kotlin', 'in_progress', 'high', 'e2c3bb0d-fec2-45b7-ab71-4205134fcffd', 'cb43c020-db97-409a-9f07-bbf62584cffc', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-06-30'),
    ('384c3992-bc02-4c29-844d-94c1a00c947c', 'App store submission', 'Submit to App Store and Google Play', 'todo', 'medium', 'e2c3bb0d-fec2-45b7-ab71-4205134fcffd', '703ad525-3074-46d2-80b5-51c70223baab', '2103b033-c935-4181-bc4e-9a9d8080bac1', '2026-07-15'),
    
    -- Database Migration tasks
    ('51593a45-a485-4146-8286-39800565ce70', 'Schema design', 'Design new database schema', 'done', 'high', '1fc891f1-2b67-4f7b-9b0b-5e5f11c29bc5', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-04-10'),
    ('ddaf5613-6906-4a2e-9141-c04edbd5b9bd', 'Data migration script', 'Write and test migration script', 'in_progress', 'high', '1fc891f1-2b67-4f7b-9b0b-5e5f11c29bc5', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-04-30'),
    ('7991f752-2e40-49e8-b707-472281e2a9d9', 'Backup and failover', 'Implement backup and failover procedures', 'todo', 'high', '1fc891f1-2b67-4f7b-9b0b-5e5f11c29bc5', 'cb43c020-db97-409a-9f07-bbf62584cffc', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-05-05'),
    ('d31de5dd-bce7-49f7-8562-7a593bc69e14', 'Performance tuning', 'Optimize queries and indexes', 'todo', 'medium', '1fc891f1-2b67-4f7b-9b0b-5e5f11c29bc5', '703ad525-3074-46d2-80b5-51c70223baab', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-05-12'),
    
    -- API Integration tasks
    ('7250e72d-c1b1-44b2-b5d5-d43cf3b79262', 'Stripe integration', 'Integrate Stripe payment processing', 'in_progress', 'high', '3f2ccece-b7a3-4daf-be41-b81a6aabcb7a', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '2026-05-01'),
    ('e679dd9d-10f5-4c2e-b421-8aca119dca9d', 'Google Analytics setup', 'Configure Google Analytics tracking', 'todo', 'medium', '3f2ccece-b7a3-4daf-be41-b81a6aabcb7a', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '2026-04-25'),
    ('a487f4ec-0fa1-45df-9d92-9a5e4948e073', 'Webhook implementation', 'Implement webhook handlers for external APIs', 'todo', 'medium', '3f2ccece-b7a3-4daf-be41-b81a6aabcb7a', 'cb43c020-db97-409a-9f07-bbf62584cffc', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '2026-05-08'),
    
    -- Security Audit tasks
    ('265e9525-17ff-4b40-8912-8353e41f2258', 'Vulnerability assessment', 'Scan for known vulnerabilities', 'done', 'high', '1023042e-e6e8-4e72-ab53-f56ccb879512', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-04-18'),
    ('5cef62f1-bf1a-42aa-87ce-aebd090a35b7', 'Penetration testing', 'Conduct authorized penetration testing', 'in_progress', 'high', '1023042e-e6e8-4e72-ab53-f56ccb879512', '703ad525-3074-46d2-80b5-51c70223baab', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-05-02'),
    ('6af9d1aa-c501-4a96-a190-abb3ec067853', 'Security recommendations', 'Compile and present security recommendations', 'todo', 'high', '1023042e-e6e8-4e72-ab53-f56ccb879512', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-05-10'),
    ('0715e8f2-e0e2-47f2-a4a9-425fc284a71c', 'Fix critical issues', 'Remediate identified critical security issues', 'todo', 'high', '1023042e-e6e8-4e72-ab53-f56ccb879512', 'c51349c5-61ca-4593-b393-3c1ceee8ac9d', '00f8ec22-1687-47cf-96d4-0c5cf82b7645', '2026-05-20');