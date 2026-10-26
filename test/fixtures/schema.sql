--
-- PostgreSQL database dump
--

\restrict B3Zk5dTWKDJIM6focSd8Ash4q1FvnwhaBH49icAsjfxwlhq2Y7eigxtOc1oOOf4

-- Dumped from database version 16.15 (Debian 16.15-1.pgdg12+2)
-- Dumped by pg_dump version 16.15 (Debian 16.15-1.pgdg12+2)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: planfix; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA planfix;


--
-- Name: vector; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS vector WITH SCHEMA public;


--
-- Name: EXTENSION vector; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION vector IS 'vector data type and ivfflat and hnsw access methods';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: task_chunks; Type: TABLE; Schema: planfix; Owner: -
--

CREATE TABLE planfix.task_chunks (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    ordinal integer NOT NULL,
    text text NOT NULL,
    embedding public.vector(1024),
    tsv tsvector GENERATED ALWAYS AS (to_tsvector('russian'::regconfig, text)) STORED,
    text_hash text NOT NULL,
    model text NOT NULL
);


--
-- Name: task_chunks_id_seq; Type: SEQUENCE; Schema: planfix; Owner: -
--

CREATE SEQUENCE planfix.task_chunks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: task_chunks_id_seq; Type: SEQUENCE OWNED BY; Schema: planfix; Owner: -
--

ALTER SEQUENCE planfix.task_chunks_id_seq OWNED BY planfix.task_chunks.id;


--
-- Name: tasks; Type: TABLE; Schema: planfix; Owner: -
--

CREATE TABLE planfix.tasks (
    task_id bigint NOT NULL,
    project_id bigint NOT NULL,
    url text NOT NULL,
    title text NOT NULL,
    original_title text NOT NULL,
    summary text NOT NULL,
    keywords text[] DEFAULT '{}'::text[] NOT NULL,
    status text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    last_activity_at timestamp with time zone,
    comments_count integer DEFAULT 0 NOT NULL,
    linked_tasks bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    summary_model text NOT NULL,
    source_hash text NOT NULL,
    processed_at timestamp with time zone NOT NULL,
    loaded_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: chunks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chunks (
    id bigint NOT NULL,
    section_id bigint NOT NULL,
    ordinal integer NOT NULL,
    text text NOT NULL,
    embedding public.vector(1024),
    tsv tsvector GENERATED ALWAYS AS (to_tsvector('russian'::regconfig, text)) STORED,
    text_hash text NOT NULL,
    model text NOT NULL
);


--
-- Name: chunks_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.chunks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: chunks_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.chunks_id_seq OWNED BY public.chunks.id;


--
-- Name: feedback; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feedback (
    query_id bigint NOT NULL,
    user_id bigint,
    helpful boolean NOT NULL,
    comment text,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: images; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.images (
    id bigint NOT NULL,
    section_id bigint NOT NULL,
    image_key text NOT NULL,
    stored_path text NOT NULL,
    caption text,
    ordinal integer NOT NULL
);


--
-- Name: images_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.images_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: images_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.images_id_seq OWNED BY public.images.id;


--
-- Name: queries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.queries (
    id bigint NOT NULL,
    kind text NOT NULL,
    query text NOT NULL,
    sections integer DEFAULT 0 NOT NULL,
    top_section_key text,
    top_score double precision,
    degraded boolean DEFAULT false NOT NULL,
    reason text,
    model text,
    prompt_tokens integer DEFAULT 0 NOT NULL,
    completion_tokens integer DEFAULT 0 NOT NULL,
    took_ms integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id bigint,
    answer text
);


--
-- Name: queries_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.queries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: queries_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.queries_id_seq OWNED BY public.queries.id;


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


--
-- Name: sections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sections (
    id bigint NOT NULL,
    section_key text NOT NULL,
    title text NOT NULL,
    breadcrumbs text[] DEFAULT '{}'::text[] NOT NULL,
    markdown text NOT NULL,
    source_path text NOT NULL,
    chm_link text,
    version text NOT NULL,
    content_hash text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: sections_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.sections_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sections_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.sections_id_seq OWNED BY public.sections.id;


--
-- Name: sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sessions (
    token_hash text NOT NULL,
    user_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    disabled_at timestamp with time zone
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: task_chunks id; Type: DEFAULT; Schema: planfix; Owner: -
--

ALTER TABLE ONLY planfix.task_chunks ALTER COLUMN id SET DEFAULT nextval('planfix.task_chunks_id_seq'::regclass);


--
-- Name: chunks id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chunks ALTER COLUMN id SET DEFAULT nextval('public.chunks_id_seq'::regclass);


--
-- Name: images id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.images ALTER COLUMN id SET DEFAULT nextval('public.images_id_seq'::regclass);


--
-- Name: queries id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queries ALTER COLUMN id SET DEFAULT nextval('public.queries_id_seq'::regclass);


--
-- Name: sections id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sections ALTER COLUMN id SET DEFAULT nextval('public.sections_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Name: task_chunks task_chunks_pkey; Type: CONSTRAINT; Schema: planfix; Owner: -
--

ALTER TABLE ONLY planfix.task_chunks
    ADD CONSTRAINT task_chunks_pkey PRIMARY KEY (id);


--
-- Name: task_chunks task_chunks_task_id_ordinal_key; Type: CONSTRAINT; Schema: planfix; Owner: -
--

ALTER TABLE ONLY planfix.task_chunks
    ADD CONSTRAINT task_chunks_task_id_ordinal_key UNIQUE (task_id, ordinal);


--
-- Name: tasks tasks_pkey; Type: CONSTRAINT; Schema: planfix; Owner: -
--

ALTER TABLE ONLY planfix.tasks
    ADD CONSTRAINT tasks_pkey PRIMARY KEY (task_id);


--
-- Name: chunks chunks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chunks
    ADD CONSTRAINT chunks_pkey PRIMARY KEY (id);


--
-- Name: chunks chunks_section_id_ordinal_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chunks
    ADD CONSTRAINT chunks_section_id_ordinal_key UNIQUE (section_id, ordinal);


--
-- Name: feedback feedback_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_pkey PRIMARY KEY (query_id);


--
-- Name: images images_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.images
    ADD CONSTRAINT images_pkey PRIMARY KEY (id);


--
-- Name: images images_section_id_image_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.images
    ADD CONSTRAINT images_section_id_image_key_key UNIQUE (section_id, image_key);


--
-- Name: queries queries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queries
    ADD CONSTRAINT queries_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: sections sections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sections
    ADD CONSTRAINT sections_pkey PRIMARY KEY (id);


--
-- Name: sections sections_section_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sections
    ADD CONSTRAINT sections_section_key_key UNIQUE (section_key);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (token_hash);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: task_chunks_model_text_hash_idx; Type: INDEX; Schema: planfix; Owner: -
--

CREATE INDEX task_chunks_model_text_hash_idx ON planfix.task_chunks USING btree (model, text_hash);


--
-- Name: task_chunks_tsv_gin_idx; Type: INDEX; Schema: planfix; Owner: -
--

CREATE INDEX task_chunks_tsv_gin_idx ON planfix.task_chunks USING gin (tsv);


--
-- Name: tasks_project_id_idx; Type: INDEX; Schema: planfix; Owner: -
--

CREATE INDEX tasks_project_id_idx ON planfix.tasks USING btree (project_id);


--
-- Name: chunks_embedding_hnsw_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX chunks_embedding_hnsw_idx ON public.chunks USING hnsw (embedding public.vector_cosine_ops);


--
-- Name: chunks_model_text_hash_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX chunks_model_text_hash_idx ON public.chunks USING btree (model, text_hash);


--
-- Name: chunks_section_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX chunks_section_id_idx ON public.chunks USING btree (section_id);


--
-- Name: chunks_tsv_gin_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX chunks_tsv_gin_idx ON public.chunks USING gin (tsv);


--
-- Name: feedback_helpful_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX feedback_helpful_idx ON public.feedback USING btree (helpful);


--
-- Name: images_image_key_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX images_image_key_idx ON public.images USING btree (image_key);


--
-- Name: images_section_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX images_section_id_idx ON public.images USING btree (section_id);


--
-- Name: queries_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX queries_created_at_idx ON public.queries USING btree (created_at DESC);


--
-- Name: queries_kind_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX queries_kind_idx ON public.queries USING btree (kind);


--
-- Name: queries_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX queries_user_id_idx ON public.queries USING btree (user_id, id DESC);


--
-- Name: sections_breadcrumbs_gin_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sections_breadcrumbs_gin_idx ON public.sections USING gin (breadcrumbs);


--
-- Name: sessions_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sessions_expires_at_idx ON public.sessions USING btree (expires_at);


--
-- Name: sessions_user_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sessions_user_id_idx ON public.sessions USING btree (user_id);


--
-- Name: task_chunks task_chunks_task_id_fkey; Type: FK CONSTRAINT; Schema: planfix; Owner: -
--

ALTER TABLE ONLY planfix.task_chunks
    ADD CONSTRAINT task_chunks_task_id_fkey FOREIGN KEY (task_id) REFERENCES planfix.tasks(task_id) ON DELETE CASCADE;


--
-- Name: chunks chunks_section_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chunks
    ADD CONSTRAINT chunks_section_id_fkey FOREIGN KEY (section_id) REFERENCES public.sections(id) ON DELETE CASCADE;


--
-- Name: feedback feedback_query_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_query_id_fkey FOREIGN KEY (query_id) REFERENCES public.queries(id) ON DELETE CASCADE;


--
-- Name: feedback feedback_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: images images_section_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.images
    ADD CONSTRAINT images_section_id_fkey FOREIGN KEY (section_id) REFERENCES public.sections(id) ON DELETE CASCADE;


--
-- Name: queries queries_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queries
    ADD CONSTRAINT queries_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sessions sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: SCHEMA planfix; Type: ACL; Schema: -; Owner: -
--

GRANT USAGE ON SCHEMA planfix TO medialog_prep;
GRANT USAGE ON SCHEMA planfix TO medialog_rt;


--
-- Name: SCHEMA public; Type: ACL; Schema: -; Owner: -
--

GRANT USAGE ON SCHEMA public TO medialog_prep;
GRANT USAGE ON SCHEMA public TO medialog_rt;


--
-- Name: TABLE task_chunks; Type: ACL; Schema: planfix; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE planfix.task_chunks TO medialog_prep;
GRANT SELECT ON TABLE planfix.task_chunks TO medialog_rt;


--
-- Name: SEQUENCE task_chunks_id_seq; Type: ACL; Schema: planfix; Owner: -
--

GRANT SELECT,USAGE ON SEQUENCE planfix.task_chunks_id_seq TO medialog_prep;


--
-- Name: TABLE tasks; Type: ACL; Schema: planfix; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE planfix.tasks TO medialog_prep;
GRANT SELECT ON TABLE planfix.tasks TO medialog_rt;


--
-- Name: TABLE chunks; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.chunks TO medialog_prep;
GRANT SELECT ON TABLE public.chunks TO medialog_rt;


--
-- Name: SEQUENCE chunks_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,USAGE ON SEQUENCE public.chunks_id_seq TO medialog_prep;


--
-- Name: TABLE feedback; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.feedback TO medialog_prep;
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.feedback TO medialog_rt;


--
-- Name: TABLE images; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.images TO medialog_prep;
GRANT SELECT ON TABLE public.images TO medialog_rt;


--
-- Name: SEQUENCE images_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,USAGE ON SEQUENCE public.images_id_seq TO medialog_prep;


--
-- Name: TABLE queries; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.queries TO medialog_prep;
GRANT SELECT,INSERT ON TABLE public.queries TO medialog_rt;


--
-- Name: COLUMN queries.user_id; Type: ACL; Schema: public; Owner: -
--

GRANT UPDATE(user_id) ON TABLE public.queries TO medialog_rt;


--
-- Name: COLUMN queries.answer; Type: ACL; Schema: public; Owner: -
--

GRANT UPDATE(answer) ON TABLE public.queries TO medialog_rt;


--
-- Name: SEQUENCE queries_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,USAGE ON SEQUENCE public.queries_id_seq TO medialog_prep;
GRANT SELECT,USAGE ON SEQUENCE public.queries_id_seq TO medialog_rt;


--
-- Name: TABLE sections; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.sections TO medialog_prep;
GRANT SELECT ON TABLE public.sections TO medialog_rt;


--
-- Name: SEQUENCE sections_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,USAGE ON SEQUENCE public.sections_id_seq TO medialog_prep;


--
-- Name: TABLE sessions; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.sessions TO medialog_prep;
GRANT SELECT,INSERT,DELETE ON TABLE public.sessions TO medialog_rt;


--
-- Name: TABLE users; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.users TO medialog_prep;
GRANT SELECT,INSERT ON TABLE public.users TO medialog_rt;


--
-- Name: COLUMN users.password_hash; Type: ACL; Schema: public; Owner: -
--

GRANT UPDATE(password_hash) ON TABLE public.users TO medialog_rt;


--
-- Name: SEQUENCE users_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,USAGE ON SEQUENCE public.users_id_seq TO medialog_prep;
GRANT SELECT,USAGE ON SEQUENCE public.users_id_seq TO medialog_rt;


--
-- Name: DEFAULT PRIVILEGES FOR SEQUENCES; Type: DEFAULT ACL; Schema: planfix; Owner: -
--

ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA planfix GRANT SELECT,USAGE ON SEQUENCES TO medialog_prep;


--
-- Name: DEFAULT PRIVILEGES FOR TABLES; Type: DEFAULT ACL; Schema: planfix; Owner: -
--

ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA planfix GRANT SELECT,INSERT,DELETE,UPDATE ON TABLES TO medialog_prep;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA planfix GRANT SELECT ON TABLES TO medialog_rt;


--
-- Name: DEFAULT PRIVILEGES FOR SEQUENCES; Type: DEFAULT ACL; Schema: public; Owner: -
--

ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT SELECT,USAGE ON SEQUENCES TO medialog_prep;


--
-- Name: DEFAULT PRIVILEGES FOR TABLES; Type: DEFAULT ACL; Schema: public; Owner: -
--

ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT SELECT,INSERT,DELETE,UPDATE ON TABLES TO medialog_prep;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT SELECT ON TABLES TO medialog_rt;


--
-- PostgreSQL database dump complete
--

\unrestrict B3Zk5dTWKDJIM6focSd8Ash4q1FvnwhaBH49icAsjfxwlhq2Y7eigxtOc1oOOf4

