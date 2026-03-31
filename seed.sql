-- Seed Data Script
-- This script uses a Common Table Expression (CTE) to insert a new resume record
-- and then uses the returned ID to insert related journey and project records.
-- Replace `auth.uid()` with a specific user UUID if needed.

WITH new_resume AS (
  INSERT INTO public.resumes (
    user_id,
    name,
    subtitle,
    slogan,
    resume_download,
    email,
    github,
    about_text,
    technical_highlights,
    work_ethic,
    contact_email,
    whatsapp,
    location,
    copywrite,
    footer_github,
    linkedin
  ) VALUES (
    '702589b3-d018-4d03-be9d-de81858dd34f', -- Uses the currently authenticated user's ID. Replace with 'UUID' if running manually.
    'John Doe',
    'Software Engineer',
    'Building scalable systems with Go and React.',
    'https://example.com/resume.pdf',
    'john@example.com',
    'https://github.com/johndoe',
    'Experienced backend developer specializing in microservices and cloud infrastructure.',
    ARRAY['Go', 'PostgreSQL', 'Docker', 'Kubernetes', 'gRPC'],
    'Committed to clean code and continuous improvement.',
    'john@example.com',
    '+1234567890',
    'San Francisco, CA',
    '© 2026 John Doe',
    'https://github.com/johndoe',
    'https://linkedin.com/in/johndoe'
  )
  RETURNING id
),
insert_journey AS (
  INSERT INTO public.journey (
    resume_id,
    type,
    title,
    company,
    date_range,
    description,
    display_order
  )
  SELECT 
    id,
    'full-time',
    'Senior Backend Engineer',
    'Tech Corp',
    '2022 - Present',
    'Architected and implemented high-performance APIs using Go.',
    0
  FROM new_resume
  UNION ALL
  SELECT 
    id,
    'full-time',
    'Backend Developer',
    'StartUp Inc',
    '2019 - 2022',
    'Developed core business logic and database schema design.',
    1
  FROM new_resume
)
INSERT INTO public.projects (
  resume_id,
  title,
  description,
  image_url,
  link,
  tags,
  display_order
)
SELECT 
  id,
  'E-commerce Platform',
  'A full-stack e-commerce solution with payment integration.',
  'https://via.placeholder.com/300',
  'https://github.com/johndoe/ecommerce',
  ARRAY['Go', 'React', 'Stripe'],
  0
FROM new_resume
UNION ALL
SELECT 
  id,
  'Task Manager CLI',
  'A command-line tool for managing daily tasks and productivity.',
  'https://via.placeholder.com/300',
  'https://github.com/johndoe/task-cli',
  ARRAY['Go', 'Cobra', 'SQLite'],
  1
FROM new_resume;
