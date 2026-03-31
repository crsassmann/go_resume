-- Drop existing tables
DROP TABLE IF EXISTS public.resumes CASCADE;
DROP TABLE IF EXISTS public.journey CASCADE;
DROP TABLE IF EXISTS public.projects CASCADE;
DROP TABLE IF EXISTS public.resume_journey CASCADE;
DROP TABLE IF EXISTS public.resume_projects CASCADE;

-- 1. Main Resume Table (Home, About, Contact, Footer)
create table public.resumes (
  id uuid default gen_random_uuid() primary key,
  user_id uuid references auth.users not null unique,
  
  -- Home
  name text,
  subtitle text,
  slogan text,
  resume_download text,
  email text,
  github text,
  
  -- About
  about_text text,
  technical_highlights text[],
  work_ethic text,
  
  -- Contact
  contact_email text,
  whatsapp text,
  location text,
  
  -- Footer
  copywrite text,
  footer_github text,
  linkedin text,
  
  created_at timestamp with time zone default timezone('utc'::text, now()) not null,
  updated_at timestamp with time zone default timezone('utc'::text, now()) not null
);

-- 2. Journey Table (List of experiences)
create table public.journey (
  id uuid default gen_random_uuid() primary key,
  resume_id uuid references public.resumes(id) on delete cascade not null,
  type text,
  title text,
  company text,
  date_range text,
  description text,
  display_order int default 0
);

-- 3. Projects Table (List of projects)
create table public.projects (
  id uuid default gen_random_uuid() primary key,
  resume_id uuid references public.resumes(id) on delete cascade not null,
  title text,
  description text,
  image_url text,
  link text,
  tags text[],
  display_order int default 0
);

-- Enable RLS
alter table public.resumes enable row level security;
alter table public.journey enable row level security;
alter table public.projects enable row level security;

-- Policies for resumes
create policy "Public resumes are viewable by everyone"
  on public.resumes for select using ( true );

create policy "Users can insert their own resume"
  on public.resumes for insert with check ( auth.uid() = user_id );

create policy "Users can update their own resume"
  on public.resumes for update using ( auth.uid() = user_id );

create policy "Users can delete their own resume"
  on public.resumes for delete using ( auth.uid() = user_id );

-- Policies for journey
create policy "Public journey entries are viewable by everyone"
  on public.journey for select using ( true );

create policy "Users can manage their journey entries"
  on public.journey for all using ( 
    auth.uid() = (select user_id from public.resumes where id = resume_id)
  );

-- Policies for projects
create policy "Public projects are viewable by everyone"
  on public.projects for select using ( true );

create policy "Users can manage their projects"
  on public.projects for all using ( 
    auth.uid() = (select user_id from public.resumes where id = resume_id)
  );
