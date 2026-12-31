-- ============================================================
-- RemoteCN 远程集 - 高质量初始种子数据
-- 演示账号默认密码均为 RemoteCN@2026 (bcrypt cost 10)
-- 正式环境请勿导入演示管理员账号
-- ============================================================

INSERT INTO users (email, display_name, password_hash, role, membership_tier, status)
VALUES
  ('admin@remotecn.local', '平台管理员', '$2a$10$RDPRpBo0AfzxshYxYJCyROQUo4App6AU2A7nfuu1zxlqJqPmqJqNu', 'admin', 'pro', 'active'),
  ('reviewer@remotecn.local', '内容审核专员', '$2a$10$RDPRpBo0AfzxshYxYJCyROQUo4App6AU2A7nfuu1zxlqJqPmqJqNu', 'reviewer', 'pro', 'active'),
  ('hr@xingyuncloud.local', '林知夏 · 星云科技 HR', '$2a$10$RDPRpBo0AfzxshYxYJCyROQUo4App6AU2A7nfuu1zxlqJqPmqJqNu', 'seeker', 'free', 'active'),
  ('dev@remotecn.local', '陈远 · 高级后端', '$2a$10$RDPRpBo0AfzxshYxYJCyROQUo4App6AU2A7nfuu1zxlqJqPmqJqNu', 'seeker', 'free', 'active')
ON CONFLICT DO NOTHING;

-- 6 家高信誉远程优先企业
INSERT INTO companies (
    owner_user_id, slug, name, legal_name, uscc,
    is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
    website_url, description, company_size, industry, headquarters, profile_extra
)
VALUES
  (
    (SELECT id FROM users WHERE email = 'hr@xingyuncloud.local'),
    'xingyun-cloud',
    '星云基础架构',
    '星云基础架构（杭州）科技有限公司',
    '91330106MA2GXXXX01',
    FALSE, FALSE, 'approved', 95,
    'https://xingyun.example.com',
    '全员异步协作的云原生数据库与可观测性基础软件团队，核心成员分布在杭州、成都、大理与新加坡。',
    '50-150人', '基础软件 / 云原生', '杭州（全远程）',
    '{"remote_culture":"Async-first，每日核心同步时间仅 2 小时","benefits":["六险一金","每年 3000 元居家办公补贴","MacBook Pro M4","弹性年假 15 天"],"timezone":"UTC+8"}'::jsonb
  ),
  (
    NULL,
    'flowsync-global',
    'FlowSync Labs',
    'FlowSync Technologies Pte. Ltd.',
    NULL,
    TRUE, FALSE, 'approved', 92,
    'https://flowsync.example.com',
    '总部位于新加坡的协作效率 SaaS 公司，面向欧美及亚太企业客户，支持中国大陆工程师通过 EOR 合规全职签约。',
    '150-300人', '出海 SaaS / AI 办公', '新加坡（亚太远程）',
    '{"remote_culture":"文档驱动文化，周会不超过 3 场","benefits":["EOR 合规代缴五险一金","USD 薪资可选","年度全球团建"],"timezone":"UTC+8 ~ UTC+2 重叠"}'::jsonb
  ),
  (
    NULL,
    'qinghe-ai',
    '清和智能',
    '上海清和人工智能科技有限公司',
    '91310115MA1KXXXX02',
    FALSE, FALSE, 'approved', 89,
    'https://qingheai.example.com',
    '专注于多模态智能体与企业知识库检索的应用层 AI 团队，工程研发全员支持国内纯远程。',
    '20-50人', 'AI / 大模型应用', '上海（研发全远程）',
    '{"remote_culture":"双周 Sprint，结果导向不打卡","benefits":["五险一金全额缴纳","API/GPU 额度补贴","年度体检"],"timezone":"UTC+8"}'::jsonb
  ),
  (
    NULL,
    'nordic-pay-io',
    'NordicPay Global',
    'NordicPay AB',
    NULL,
    TRUE, FALSE, 'approved', 90,
    'https://nordicpay.example.com',
    '欧洲跨境支付基础设施团队，亚太分布式工程组常年招聘熟悉 Go/PostgreSQL 的资深工程师，支持异步协作。',
    '300-500人', 'FinTech / 跨境支付', '斯德哥尔摩（全球异步）',
    '{"remote_culture":"强异步，RFC 评审制","benefits":["USD 结算","年度 25 天带薪假","学习预算 $2000/年"],"timezone":"北京时间 15:00-18:00 可选重叠"}'::jsonb
  ),
  (
    NULL,
    'lanhai-design',
    '蓝海数字产品工作室',
    '深圳市蓝海数字创意有限公司',
    '91440300MA5DXXXX03',
    FALSE, FALSE, 'approved', 84,
    'https://lanhai.example.com',
    '服务出海消费品牌与独立开发者的设计工程工作室，长期招募混合办公及项目制资深设计师与前端。',
    '20-50人', '设计工程 / 出海品牌', '深圳（混合/远程）',
    '{"remote_culture":"每周二线下复盘，其余时间远程","benefits":["五险一金","弹性上下班","项目奖金"],"timezone":"UTC+8"}'::jsonb
  ),
  (
    NULL,
    'zhichuang-studio',
    '智创开源协作社',
    '成都智创软件工作室',
    '91510100MA6CXXXX04',
    FALSE, FALSE, 'pending', 74,
    'https://zhichuang.example.com',
    '围绕 Rust/Go 生态提供开源企业支持与定制开发的分布式小团队。',
    '10-20人', '开源软件 / 开发者工具', '成都（远程）',
    '{"remote_culture":"GitHub PR 驱动协作","benefits":["五险一金","季度利润分红"],"timezone":"UTC+8"}'::jsonb
  )
ON CONFLICT (slug) DO NOTHING;

-- 10 条精选远程岗位
INSERT INTO jobs (
    company_id, posted_by_user_id, slug, title, category, work_mode, source_type,
    salary_min, salary_max, salary_currency, salary_period,
    social_security_type, english_level, is_outsourcing,
    tags, location_hint, experience_hint, summary, description_md,
    apply_type, apply_target, extra, status, is_featured, featured_until,
    verified_real_count, published_at, expires_at
)
VALUES
  (
    (SELECT id FROM companies WHERE slug = 'xingyun-cloud'),
    (SELECT id FROM users WHERE email = 'hr@xingyuncloud.local'),
    'xingyun-senior-go-postgres-engineer',
    '资深 Go / PostgreSQL 后端架构师（全远程）',
    'backend', 'remote_cn', 'curated_direct',
    35000, 55000, 'CNY', 'monthly',
    'five_one', 'reading', FALSE,
    ARRAY['go','postgresql','pgbouncer','redis','distributed-systems'],
    '中国大陆全境纯远程（不打卡）',
    '5-10年',
    '主导高并发分布式核心链路设计与 PostgreSQL 深度性能调优，直面技术合伙人，五险一金全额缴纳。',
    E'## 岗位职责\n- 主导云原生控制台与元数据服务架构演进（Go + Gin + pgx/v5 + sqlc）。\n- 负责 PostgreSQL 索引优化、分区表治理与 PgBouncer Transaction Pooling 高并发压测。\n- 与分布式团队通过 RFC 文档进行异步技术评审。\n\n## 任职要求\n- 5 年以上 Go 服务端高并发实战经验，熟悉并发安全与性能剖析（pprof）。\n- 深入理解 PostgreSQL 事务隔离、MVCC、GIN/BTree 索引原理。\n- 具备良好书面表达能力，能适应文档驱动的异步远程协作。\n\n## 我们提供\n- 全额六险一金 + 14 薪绩效奖金。\n- 每年 3000 元居家办公设备补贴，顶配 MacBook Pro。\n- 零打卡、零无效会议，真实纯远程。',
    'email', 'jobs@xingyun.example.com',
    '{"timezone_overlap":"UTC+8 14:00-17:00","async_ratio":80,"interview_rounds":3,"benefits":["六险一金","14薪","设备补贴","弹性年假"]}'::jsonb,
    'published', TRUE, NOW() + INTERVAL '30 days',
    7, NOW() - INTERVAL '2 hours', NOW() + INTERVAL '60 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'flowsync-global'),
    NULL,
    'flowsync-staff-nextjs-fullstack-overseas',
    'Staff Fullstack Engineer (Next.js / Go) · 亚太远程',
    'fullstack', 'overseas_async', 'curated_direct',
    6500, 9500, 'USD', 'monthly',
    'eor', 'working', FALSE,
    ARRAY['nextjs','typescript','go','postgresql','saas'],
    '支持中国大陆通过 EOR 合规全职签约',
    '5年以上',
    '新加坡出海协作 SaaS，USD 月薪结算 + EOR 代缴国内五险一金，团队文档驱动、异步友好。',
    E'## About the Role\nJoin FlowSync''s core product engineering team building real-time collaborative workspaces used by 40,000+ teams worldwide.\n\n## What You''ll Do\n- Own end-to-end features across Next.js (App Router, RSC, TypeScript) and Go microservices.\n- Collaborate asynchronously with product designers in Singapore, Tokyo, and Berlin.\n- Drive Core Web Vitals optimization and reliable API contracts.\n\n## Requirements\n- Strong TypeScript / React / Next.js and Go or Node.js backend skills.\n- Comfortable writing clear English specs and reviewing PRs asynchronously.\n- China mainland engineers supported via Deel/Remote EOR (含五险一金).',
    'external_url', 'https://flowsync.example.com/careers/staff-fullstack',
    '{"timezone_overlap":"UTC+8 10:00-15:00","async_ratio":75,"interview_rounds":4,"benefits":["EOR合规五险一金","USD月薪","全球团建"]}'::jsonb,
    'published', TRUE, NOW() + INTERVAL '21 days',
    5, NOW() - INTERVAL '6 hours', NOW() + INTERVAL '45 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'qinghe-ai'),
    NULL,
    'qinghe-ai-agent-engineer-remote',
    'AI Agent 应用开发工程师（RAG / Python / Go）',
    'ai', 'remote_cn', 'curated_direct',
    28000, 48000, 'CNY', 'monthly',
    'five_one', 'reading', FALSE,
    ARRAY['llm','rag','pgvector','python','go'],
    '国内纯远程（可选上海线下交流）',
    '2-6年',
    '打造企业级多模态知识库与工作流 Agent，全量使用 PostgreSQL + pgvector 落地生产检索。',
    E'## 岗位职责\n- 构建可控、可评测的企业级 Agent 工作流与工具调用框架。\n- 优化基于 pgvector 的混合检索（语义 + 关键词）与 Rerank 效果。\n- 建设线上 Prompt 回归评测与 Latency/Token 成本监控。\n\n## 任职要求\n- 熟悉 Python 或 Go，有真实上线的 RAG / Agent 项目经验。\n- 对向量数据库、Embedding 模型与评估指标有扎实理解。\n- 欢迎开源贡献者与独立开发者投递。',
    'email', 'talent@qingheai.example.com',
    '{"timezone_overlap":"UTC+8 13:30-18:00","async_ratio":70,"interview_rounds":3,"benefits":["五险一金","GPU/API补贴","弹性办公"]}'::jsonb,
    'published', FALSE, NULL,
    3, NOW() - INTERVAL '14 hours', NOW() + INTERVAL '45 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'nordic-pay-io'),
    NULL,
    'nordicpay-senior-backend-payments-async',
    'Senior Backend Engineer — Payment Core (Global Async)',
    'backend', 'overseas_async', 'curated_direct',
    80000, 115000, 'USD', 'yearly',
    'self_managed', 'fluent', FALSE,
    ARRAY['go','postgresql','fintech','kafka','high-availability'],
    '全球全异步（北京时间 15:00-18:00 可选同步）',
    '5年以上',
    '欧洲跨境支付核心账务系统，强一致性事务与高并发处理，全英文异步沟通，年薪 $80k-$115k。',
    E'## Role Summary\nBuild reliable, idempotent payment rails processing millions of cross-border transactions weekly.\n\n## Key Skills\n- Deep expertise in Go, PostgreSQL (acid transactions, locking, advisory patterns), and distributed systems.\n- Experience in fintech, billing, ledger, or high-reliability SaaS.\n- Fluent written and spoken English for RFC reviews and incident retrospectives.',
    'external_url', 'https://nordicpay.example.com/jobs/payment-core',
    '{"timezone_overlap":"UTC+8 15:00-18:00","async_ratio":90,"interview_rounds":4,"benefits":["25天带薪年假","学习预算$2000","USD结算"]}'::jsonb,
    'published', FALSE, NULL,
    4, NOW() - INTERVAL '1 day', NOW() + INTERVAL '60 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'xingyun-cloud'),
    (SELECT id FROM users WHERE email = 'hr@xingyuncloud.local'),
    'xingyun-senior-frontend-nextjs-seo',
    '高级前端工程师（Next.js / 设计系统 / SEO）',
    'frontend', 'remote_cn', 'curated_direct',
    25000, 40000, 'CNY', 'monthly',
    'five_one', 'reading', FALSE,
    ARRAY['nextjs','react','typescript','tailwind','seo'],
    '中国大陆全境纯远程',
    '3-7年',
    '负责云原生控制台与开发者文档站，追求极致的交互流畅度、信息密度与首屏 LCP 性能。',
    E'## 岗位职责\n- 使用 Next.js (App Router)、TypeScript、Tailwind CSS 与 shadcn/ui 构建高性能 Web 应用。\n- 负责 SSR/ISR 缓存策略、SEO 结构化数据与 Core Web Vitals 指标优化。\n- 维护团队内部组件库与无障碍交互规范。\n\n## 任职要求\n- 精通 React/Next.js 与 TypeScript 类型工程。\n- 对视觉排版与高信噪比产品界面有极致审美。',
    'email', 'jobs@xingyun.example.com',
    '{"timezone_overlap":"UTC+8 14:00-17:00","async_ratio":75,"interview_rounds":3,"benefits":["六险一金","居家补贴","14薪"]}'::jsonb,
    'published', FALSE, NULL,
    2, NOW() - INTERVAL '2 days', NOW() + INTERVAL '45 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'lanhai-design'),
    NULL,
    'lanhai-product-designer-hybrid-sz',
    '高级产品设计师（SaaS / 设计系统）· 混合办公',
    'design', 'hybrid_cn', 'curated_direct',
    22000, 35000, 'CNY', 'monthly',
    'five_one', 'working', FALSE,
    ARRAY['figma','design-system','saas','ux'],
    '深圳南山（每周二到岗，其余远程）',
    '3-6年',
    '主导面向全球用户的开发者工具与 SaaS 产品体验设计，打造高辨识度极简 UI 语言。',
    E'## 岗位职责\n- 独立负责核心产品模块的信息架构、交互原型与高保真视觉规范。\n- 建设并维护跨 Web 与移动端的 Figma Design System。\n- 与前端工程师紧密协作，把控设计还原度与微交互细节。',
    'email', 'design@lanhai.example.com',
    '{"timezone_overlap":"UTC+8","async_ratio":60,"interview_rounds":2,"benefits":["五险一金","弹性上下班","项目奖金"]}'::jsonb,
    'published', FALSE, NULL,
    1, NOW() - INTERVAL '3 days', NOW() + INTERVAL '30 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'zhichuang-studio'),
    NULL,
    'zhichuang-devops-k8s-contract',
    '云原生 SRE / K8s 架构顾问（项目制可转全职）',
    'devops', 'contract_project', 'curated_direct',
    400, 650, 'CNY', 'hourly',
    'none', 'reading', FALSE,
    ARRAY['kubernetes','terraform','observability','postgresql','linux'],
    '全国远程 · 每周投入 15-25 小时',
    '5年以上',
    '协助开源软件客户完成多集群高可用部署、监控告警体系与数据库容灾演练，按时透明结算。',
    E'## 合作内容\n- 评估现有 Kubernetes 与 PostgreSQL 高可用架构瓶颈并输出整改方案。\n- 落地 Prometheus + Grafana + OpenTelemetry 全链路观测体系。\n- 周期 3 个月起，按周结款，表现优异可转全职纯远程。',
    'wechat', 'zhichuang_ops',
    '{"timezone_overlap":"UTC+8 晚上/周末弹性","async_ratio":85,"interview_rounds":2,"benefits":["按周结算","时间高度自由"]}'::jsonb,
    'published', FALSE, NULL,
    1, NOW() - INTERVAL '4 days', NOW() + INTERVAL '30 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'flowsync-global'),
    NULL,
    'flowsync-product-manager-ai-workflow',
    '资深产品经理（AI 工作流 / 出海 B2B）',
    'product', 'overseas_async', 'aggregated',
    5500, 8000, 'USD', 'monthly',
    'eor', 'fluent', FALSE,
    ARRAY['product','ai','b2b-saas','growth'],
    '亚太远程（需英文撰写 PRD）',
    '4年以上',
    '从 0 到 1 规划出海协作产品的 AI 自动化工作流模块，全网精选聚合岗位（会员专属深度解读）。',
    E'## 岗位概述\n该岗位为全网高信噪比聚合信息，已初步核验招聘主体官网有效性。\n\n## 核心职责\n- 负责北美与欧洲 B2B 客户需求洞察，撰写英文 PRD 与数据验证指标。\n- 推动 AI 智能体摘要、自动分类与跨应用触发器功能上线。',
    'external_url', 'https://flowsync.example.com/careers/pm-ai',
    '{"timezone_overlap":"UTC+8 10:00-15:00","async_ratio":70,"interview_rounds":3}'::jsonb,
    'published', FALSE, NULL,
    0, NOW() - INTERVAL '5 days', NOW() + INTERVAL '30 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'qinghe-ai'),
    NULL,
    'qinghe-data-engineer-remote-cn',
    '资深数据工程师（ClickHouse / PostgreSQL / ETL）',
    'data', 'remote_cn', 'aggregated',
    26000, 42000, 'CNY', 'monthly',
    'five_one', 'none', FALSE,
    ARRAY['postgresql','clickhouse','sql','airflow','python'],
    '中国大陆远程（无英语要求）',
    '3-6年',
    '负责多模态数据清洗管道与离线/实时数仓建设，服务模型评测与核心业务 BI 看板。',
    E'## 岗位职责\n- 设计稳定高效的 ETL 数据流水线，保障百万级文档与日志清洗质量。\n- 优化 ClickHouse 与 PostgreSQL 查询性能，支撑实时分析需求。',
    'email', 'data@qingheai.example.com',
    '{"timezone_overlap":"UTC+8","async_ratio":65,"interview_rounds":3}'::jsonb,
    'published', FALSE, NULL,
    0, NOW() - INTERVAL '6 days', NOW() + INTERVAL '30 days'
  ),
  (
    (SELECT id FROM companies WHERE slug = 'lanhai-design'),
    NULL,
    'lanhai-growth-marketing-overseas',
    '出海增长运营（SEO / 内容营销 / 社区）',
    'marketing', 'remote_cn', 'curated_direct',
    18000, 30000, 'CNY', 'monthly',
    'five_one', 'working', FALSE,
    ARRAY['seo','content','growth','community','saas'],
    '国内全远程（弹性工作制）',
    '2-5年',
    '负责开发者工具与独立 SaaS 的全球 SEO 自然流量增长、Newsletter 运营与社媒矩阵冷启动。',
    E'## 岗位职责\n- 制定英文与中文双语 SEO 内容策略，持续拉升自然搜索流量与转化。\n- 运营 Product Hunt、X (Twitter)、Reddit 与微信生态技术社区。',
    'email', 'growth@lanhai.example.com',
    '{"timezone_overlap":"UTC+8","async_ratio":75,"interview_rounds":2,"benefits":["五险一金","增长奖金","弹性办公"]}'::jsonb,
    'published', FALSE, NULL,
    2, NOW() - INTERVAL '7 days', NOW() + INTERVAL '30 days'
  )
ON CONFLICT (slug) DO NOTHING;

-- 示范众包反馈记录
INSERT INTO job_feedbacks (job_id, company_id, reporter_user_id, feedback_type, comment, review_status)
VALUES
  (
    (SELECT id FROM jobs WHERE slug = 'xingyun-senior-go-postgres-engineer'),
    (SELECT id FROM companies WHERE slug = 'xingyun-cloud'),
    (SELECT id FROM users WHERE email = 'dev@remotecn.local'),
    'verified_real',
    '已走完三轮技术面，面试官确实全远程办公，薪资结构与六险一金缴纳比例和 JD 一致。',
    'confirmed'
  )
ON CONFLICT DO NOTHING;

-- 绑定示范认证企业负责人
INSERT INTO company_members (company_id, user_id, member_role, contact_title, status)
SELECT c.id, u.id, 'owner', '招聘负责人', 'active'
FROM companies c, users u
WHERE c.slug = 'xingyun-cloud' AND u.email = 'hr@xingyuncloud.local'
ON CONFLICT (company_id, user_id) DO NOTHING;

-- 默认系统参数与收款渠道配置
INSERT INTO system_settings (key, value)
VALUES
  ('payment_config', '{
    "wechat_pay": {"enabled": true, "mch_id": "", "app_id": "", "notify_url": "https://api.nomadport.cn/api/v1/webhooks/wechat"},
    "alipay": {"enabled": true, "app_id": "", "notify_url": "https://api.nomadport.cn/api/v1/webhooks/alipay"},
    "mock_dev_enabled": true,
    "pricing": {"pro_monthly_yuan": 49, "pro_yearly_yuan": 349, "feature_7d_yuan": 199, "feature_30d_yuan": 599}
  }'::jsonb),
  ('platform_config', '{
    "site_name": "Nomad Port",
    "icp_number": "沪ICP备2026000001号",
    "hr_license_number": "人社网招备字〔2026〕001号",
    "require_captcha": true,
    "auto_freeze_on_report": true
  }'::jsonb)
ON CONFLICT (key) DO NOTHING;
