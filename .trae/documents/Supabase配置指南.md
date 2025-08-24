# Supabase配置指南

## 1. 项目初始化

### 1.1 创建Supabase项目

1. 访问 [Supabase官网](https://supabase.com)
2. 点击 "Start your project" 创建新项目
3. 选择组织并填写项目信息：
   - Project name: `easyhomework`
   - Database password: 设置强密码
   - Region: 选择离用户最近的区域
4. 等待项目创建完成（约2分钟）

### 1.2 获取项目配置

项目创建完成后，在项目设置页面获取以下信息：

```bash
# 项目URL
SUPABASE_URL=https://your-project-id.supabase.co

# 匿名密钥（用于客户端）
SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

# 服务密钥（用于服务端，保密）
SUPABASE_SERVICE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## 2. 数据库表结构

### 2.1 执行SQL脚本

在Supabase控制台的SQL编辑器中执行以下脚本：

```sql
-- ============================================
-- 家庭作业管理平台数据库初始化脚本
-- ============================================

-- 1. 创建家庭表
CREATE TABLE IF NOT EXISTS families (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 2. 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('parent', 'child', 'grandparent')),
    family_id UUID REFERENCES families(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 3. 创建作业表
CREATE TABLE IF NOT EXISTS homework (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    subject VARCHAR(50) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'submitted', 'reviewed')),
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    family_id UUID REFERENCES families(id) ON DELETE CASCADE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 4. 创建提交表
CREATE TABLE IF NOT EXISTS submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    homework_id UUID REFERENCES homework(id) ON DELETE CASCADE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    status VARCHAR(50) NOT NULL,
    submitted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(homework_id, user_id)
);

-- 5. 创建文件附件表
CREATE TABLE IF NOT EXISTS file_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID REFERENCES submissions(id) ON DELETE CASCADE NOT NULL,
    filename VARCHAR(255) NOT NULL,
    file_url TEXT NOT NULL,
    file_type VARCHAR(50) NOT NULL,
    file_size INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 6. 创建批改表
CREATE TABLE IF NOT EXISTS reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    homework_id UUID REFERENCES homework(id) ON DELETE CASCADE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    score INTEGER CHECK (score >= 1 AND score <= 5),
    comment TEXT,
    encouragement TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(homework_id, user_id)
);

-- ============================================
-- 创建索引以提高查询性能
-- ============================================

-- 用户表索引
CREATE INDEX IF NOT EXISTS idx_users_family_id ON users(family_id);
CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- 作业表索引
CREATE INDEX IF NOT EXISTS idx_homework_family_id ON homework(family_id);
CREATE INDEX IF NOT EXISTS idx_homework_due_date ON homework(due_date);
CREATE INDEX IF NOT EXISTS idx_homework_status ON homework(status);
CREATE INDEX IF NOT EXISTS idx_homework_subject ON homework(subject);
CREATE INDEX IF NOT EXISTS idx_homework_created_at ON homework(created_at DESC);

-- 提交表索引
CREATE INDEX IF NOT EXISTS idx_submissions_homework_id ON submissions(homework_id);
CREATE INDEX IF NOT EXISTS idx_submissions_user_id ON submissions(user_id);
CREATE INDEX IF NOT EXISTS idx_submissions_submitted_at ON submissions(submitted_at DESC);

-- 文件附件表索引
CREATE INDEX IF NOT EXISTS idx_file_attachments_submission_id ON file_attachments(submission_id);

-- 批改表索引
CREATE INDEX IF NOT EXISTS idx_reviews_homework_id ON reviews(homework_id);
CREATE INDEX IF NOT EXISTS idx_reviews_user_id ON reviews(user_id);
CREATE INDEX IF NOT EXISTS idx_reviews_created_at ON reviews(created_at DESC);

-- ============================================
-- 创建更新时间触发器
-- ============================================

-- 创建更新时间函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为需要的表添加更新时间触发器
CREATE TRIGGER update_families_updated_at BEFORE UPDATE ON families
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_homework_updated_at BEFORE UPDATE ON homework
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_submissions_updated_at BEFORE UPDATE ON submissions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_reviews_updated_at BEFORE UPDATE ON reviews
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

### 2.2 权限配置

```sql
-- ============================================
-- 行级安全策略配置
-- ============================================

-- 启用行级安全
ALTER TABLE families ENABLE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE homework ENABLE ROW LEVEL SECURITY;
ALTER TABLE submissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE file_attachments ENABLE ROW LEVEL SECURITY;
ALTER TABLE reviews ENABLE ROW LEVEL SECURITY;

-- 家庭表权限策略
CREATE POLICY "Users can view their own family" ON families
    FOR SELECT USING (
        id IN (
            SELECT family_id FROM users 
            WHERE id = auth.uid()::uuid
        )
    );

CREATE POLICY "Users can update their own family" ON families
    FOR UPDATE USING (
        id IN (
            SELECT family_id FROM users 
            WHERE id = auth.uid()::uuid AND role = 'parent'
        )
    );

-- 用户表权限策略
CREATE POLICY "Users can view family members" ON users
    FOR SELECT USING (
        family_id IN (
            SELECT family_id FROM users 
            WHERE id = auth.uid()::uuid
        )
    );

CREATE POLICY "Users can update their own profile" ON users
    FOR UPDATE USING (id = auth.uid()::uuid);

-- 作业表权限策略
CREATE POLICY "Family members can view homework" ON homework
    FOR SELECT USING (
        family_id IN (
            SELECT family_id FROM users 
            WHERE id = auth.uid()::uuid
        )
    );

CREATE POLICY "Parents can create homework" ON homework
    FOR INSERT WITH CHECK (
        family_id IN (
            SELECT family_id FROM users 
            WHERE id = auth.uid()::uuid AND role = 'parent'
        )
    );

CREATE POLICY "Parents can update homework" ON homework
    FOR UPDATE USING (
        family_id IN (
            SELECT family_id FROM users 
            WHERE id = auth.uid()::uuid AND role = 'parent'
        )
    );

-- 提交表权限策略
CREATE POLICY "Family members can view submissions" ON submissions
    FOR SELECT USING (
        homework_id IN (
            SELECT id FROM homework 
            WHERE family_id IN (
                SELECT family_id FROM users 
                WHERE id = auth.uid()::uuid
            )
        )
    );

CREATE POLICY "Users can create their own submissions" ON submissions
    FOR INSERT WITH CHECK (
        user_id = auth.uid()::uuid AND
        homework_id IN (
            SELECT id FROM homework 
            WHERE family_id IN (
                SELECT family_id FROM users 
                WHERE id = auth.uid()::uuid
            )
        )
    );

CREATE POLICY "Users can update their own submissions" ON submissions
    FOR UPDATE USING (user_id = auth.uid()::uuid);

-- 文件附件表权限策略
CREATE POLICY "Family members can view attachments" ON file_attachments
    FOR SELECT USING (
        submission_id IN (
            SELECT id FROM submissions 
            WHERE homework_id IN (
                SELECT id FROM homework 
                WHERE family_id IN (
                    SELECT family_id FROM users 
                    WHERE id = auth.uid()::uuid
                )
            )
        )
    );

CREATE POLICY "Users can create attachments for their submissions" ON file_attachments
    FOR INSERT WITH CHECK (
        submission_id IN (
            SELECT id FROM submissions 
            WHERE user_id = auth.uid()::uuid
        )
    );

-- 批改表权限策略
CREATE POLICY "Family members can view reviews" ON reviews
    FOR SELECT USING (
        homework_id IN (
            SELECT id FROM homework 
            WHERE family_id IN (
                SELECT family_id FROM users 
                WHERE id = auth.uid()::uuid
            )
        )
    );

CREATE POLICY "Parents can create reviews" ON reviews
    FOR INSERT WITH CHECK (
        user_id = auth.uid()::uuid AND
        user_id IN (
            SELECT id FROM users 
            WHERE role = 'parent'
        ) AND
        homework_id IN (
            SELECT id FROM homework 
            WHERE family_id IN (
                SELECT family_id FROM users 
                WHERE id = auth.uid()::uuid
            )
        )
    );

CREATE POLICY "Parents can update their reviews" ON reviews
    FOR UPDATE USING (
        user_id = auth.uid()::uuid AND
        user_id IN (
            SELECT id FROM users 
            WHERE role = 'parent'
        )
    );
```

### 2.3 初始化测试数据

```sql
-- ============================================
-- 插入测试数据
-- ============================================

-- 插入测试家庭
INSERT INTO families (id, name) VALUES 
('550e8400-e29b-41d4-a716-446655440000', '张家'),
('550e8400-e29b-41d4-a716-446655440010', '李家')
ON CONFLICT (id) DO NOTHING;

-- 插入测试用户
INSERT INTO users (id, phone, name, role, family_id) VALUES 
-- 张家成员
('550e8400-e29b-41d4-a716-446655440001', '13800138000', '张爸爸', 'parent', '550e8400-e29b-41d4-a716-446655440000'),
('550e8400-e29b-41d4-a716-446655440002', '13800138001', '小明', 'child', '550e8400-e29b-41d4-a716-446655440000'),
('550e8400-e29b-41d4-a716-446655440003', '13800138002', '张奶奶', 'grandparent', '550e8400-e29b-41d4-a716-446655440000'),
-- 李家成员
('550e8400-e29b-41d4-a716-446655440011', '13800138010', '李妈妈', 'parent', '550e8400-e29b-41d4-a716-446655440010'),
('550e8400-e29b-41d4-a716-446655440012', '13800138011', '小红', 'child', '550e8400-e29b-41d4-a716-446655440010')
ON CONFLICT (phone) DO NOTHING;

-- 插入测试作业
INSERT INTO homework (id, title, description, subject, status, due_date, family_id) VALUES 
('660e8400-e29b-41d4-a716-446655440001', '数学练习题', '完成课本第三章的所有练习题，注意计算步骤', '数学', 'pending', '2024-01-20 18:00:00+00', '550e8400-e29b-41d4-a716-446655440000'),
('660e8400-e29b-41d4-a716-446655440002', '英语单词背诵', '背诵Unit 5的所有单词，准备明天听写', '英语', 'submitted', '2024-01-19 20:00:00+00', '550e8400-e29b-41d4-a716-446655440000'),
('660e8400-e29b-41d4-a716-446655440003', '语文作文', '写一篇关于春节的作文，不少于300字', '语文', 'reviewed', '2024-01-18 17:00:00+00', '550e8400-e29b-41d4-a716-446655440000'),
('660e8400-e29b-41d4-a716-446655440004', '科学实验报告', '观察植物生长，记录一周的变化', '科学', 'pending', '2024-01-25 16:00:00+00', '550e8400-e29b-41d4-a716-446655440010')
ON CONFLICT (id) DO NOTHING;

-- 插入测试提交记录
INSERT INTO submissions (id, homework_id, user_id, status, submitted_at) VALUES 
('770e8400-e29b-41d4-a716-446655440001', '660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440002', '已完全完成', '2024-01-19 15:30:00+00'),
('770e8400-e29b-41d4-a716-446655440002', '660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002', '基本完成', '2024-01-18 14:20:00+00')
ON CONFLICT (homework_id, user_id) DO NOTHING;

-- 插入测试批改记录
INSERT INTO reviews (id, homework_id, user_id, score, comment, encouragement) VALUES 
('880e8400-e29b-41d4-a716-446655440001', '660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440001', 4, '作文写得很好，语言流畅，内容丰富。注意个别字的书写。', '继续保持，你的写作能力在不断提高！')
ON CONFLICT (homework_id, user_id) DO NOTHING;
```

## 3. 存储桶配置

### 3.1 创建文件存储桶

在Supabase控制台的Storage页面：

1. 点击 "Create bucket"
2. 设置桶名称：`homework-files`
3. 设置为公开访问：`Public bucket`
4. 点击 "Create bucket"

### 3.2 存储桶权限策略

```sql
-- 文件存储权限策略
CREATE POLICY "Family members can upload files" ON storage.objects
    FOR INSERT WITH CHECK (
        bucket_id = 'homework-files' AND
        auth.uid()::text IN (
            SELECT id::text FROM users
        )
    );

CREATE POLICY "Family members can view files" ON storage.objects
    FOR SELECT USING (
        bucket_id = 'homework-files' AND
        auth.uid()::text IN (
            SELECT id::text FROM users
        )
    );

CREATE POLICY "Users can delete their own files" ON storage.objects
    FOR DELETE USING (
        bucket_id = 'homework-files' AND
        owner = auth.uid()::text
    );
```

## 4. 认证配置

### 4.1 启用认证提供商

在Supabase控制台的Authentication页面：

1. 进入 "Providers" 标签
2. 启用 "Phone" 认证
3. 配置短信服务商（推荐使用Twilio）：
   ```
   Twilio Account SID: your-account-sid
   Twilio Auth Token: your-auth-token
   Twilio Phone Number: your-twilio-number
   ```

### 4.2 自定义认证函数

```sql
-- 创建自定义登录函数
CREATE OR REPLACE FUNCTION custom_phone_login(phone_number text, verification_code text)
RETURNS json
LANGUAGE plpgsql
SECURITY DEFINER
AS $$
DECLARE
    user_record users%ROWTYPE;
    family_record families%ROWTYPE;
    jwt_token text;
BEGIN
    -- 验证验证码（这里简化处理，实际应该验证真实的验证码）
    IF verification_code != '123456' THEN
        RETURN json_build_object('error', 'Invalid verification code');
    END IF;
    
    -- 查找用户
    SELECT * INTO user_record FROM users WHERE phone = phone_number;
    
    IF NOT FOUND THEN
        RETURN json_build_object('error', 'User not found');
    END IF;
    
    -- 查找家庭信息
    SELECT * INTO family_record FROM families WHERE id = user_record.family_id;
    
    -- 生成JWT token（实际应该使用Supabase的auth.sign函数）
    jwt_token := 'mock-jwt-token-' || user_record.id;
    
    RETURN json_build_object(
        'token', jwt_token,
        'user', row_to_json(user_record),
        'family', row_to_json(family_record)
    );
END;
$$;
```

## 5. 实时订阅配置

### 5.1 启用实时功能

```sql
-- 为需要实时更新的表启用实时功能
ALTER PUBLICATION supabase_realtime ADD TABLE homework;
ALTER PUBLICATION supabase_realtime ADD TABLE submissions;
ALTER PUBLICATION supabase_realtime ADD TABLE reviews;
```

### 5.2 前端实时订阅示例

```javascript
// 订阅作业更新
const homeworkSubscription = supabase
  .channel('homework-changes')
  .on(
    'postgres_changes',
    {
      event: '*',
      schema: 'public',
      table: 'homework',
      filter: `family_id=eq.${familyId}`
    },
    (payload) => {
      console.log('Homework updated:', payload)
      // 更新本地状态
    }
  )
  .subscribe()

// 订阅提交更新
const submissionSubscription = supabase
  .channel('submission-changes')
  .on(
    'postgres_changes',
    {
      event: '*',
      schema: 'public',
      table: 'submissions'
    },
    (payload) => {
      console.log('Submission updated:', payload)
      // 更新本地状态
    }
  )
  .subscribe()
```

## 6. 数据库函数

### 6.1 统计函数

```sql
-- 获取家庭作业统计
CREATE OR REPLACE FUNCTION get_homework_stats(family_uuid uuid)
RETURNS json
LANGUAGE plpgsql
AS $$
DECLARE
    total_count integer;
    pending_count integer;
    submitted_count integer;
    reviewed_count integer;
BEGIN
    SELECT COUNT(*) INTO total_count
    FROM homework
    WHERE family_id = family_uuid;
    
    SELECT COUNT(*) INTO pending_count
    FROM homework
    WHERE family_id = family_uuid AND status = 'pending';
    
    SELECT COUNT(*) INTO submitted_count
    FROM homework
    WHERE family_id = family_uuid AND status = 'submitted';
    
    SELECT COUNT(*) INTO reviewed_count
    FROM homework
    WHERE family_id = family_uuid AND status = 'reviewed';
    
    RETURN json_build_object(
        'total', total_count,
        'pending', pending_count,
        'submitted', submitted_count,
        'reviewed', reviewed_count
    );
END;
$$;

-- 获取今日作业
CREATE OR REPLACE FUNCTION get_today_homework(family_uuid uuid, user_role text)
RETURNS SETOF homework
LANGUAGE plpgsql
AS $$
BEGIN
    IF user_role = 'grandparent' THEN
        -- 祖父母只看待完成的作业
        RETURN QUERY
        SELECT h.*
        FROM homework h
        WHERE h.family_id = family_uuid
          AND h.status = 'pending'
          AND DATE(h.due_date) = CURRENT_DATE
        ORDER BY h.due_date ASC;
    ELSE
        -- 其他角色看所有今日作业
        RETURN QUERY
        SELECT h.*
        FROM homework h
        WHERE h.family_id = family_uuid
          AND DATE(h.due_date) = CURRENT_DATE
        ORDER BY h.due_date ASC;
    END IF;
END;
$$;
```

### 6.2 数据清理函数

```sql
-- 清理过期文件
CREATE OR REPLACE FUNCTION cleanup_old_files()
RETURNS void
LANGUAGE plpgsql
AS $$
BEGIN
    -- 删除30天前的文件记录
    DELETE FROM file_attachments
    WHERE created_at < NOW() - INTERVAL '30 days';
    
    -- 删除90天前的已完成作业
    DELETE FROM homework
    WHERE status = 'reviewed'
      AND created_at < NOW() - INTERVAL '90 days';
END;
$$;

-- 创建定时任务（需要pg_cron扩展）
-- SELECT cron.schedule('cleanup-old-files', '0 2 * * *', 'SELECT cleanup_old_files();');
```

## 7. 备份和恢复

### 7.1 自动备份配置

Supabase提供自动备份功能，在项目设置中启用：

1. 进入项目设置 → Database
2. 启用 "Point in Time Recovery"
3. 设置备份保留期（推荐7天）

### 7.2 手动备份脚本

```bash
#!/bin/bash

# 设置变量
PROJECT_ID="your-project-id"
DATABASE_URL="postgresql://postgres:[password]@db.[project-id].supabase.co:5432/postgres"
BACKUP_DIR="./backups"
DATE=$(date +"%Y%m%d_%H%M%S")

# 创建备份目录
mkdir -p $BACKUP_DIR

# 备份数据库
pg_dump $DATABASE_URL > "$BACKUP_DIR/backup_$DATE.sql"

# 压缩备份文件
gzip "$BACKUP_DIR/backup_$DATE.sql"

# 删除7天前的备份
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +7 -delete

echo "Backup completed: backup_$DATE.sql.gz"
```

## 8. 监控和性能优化

### 8.1 性能监控查询

```sql
-- 查看慢查询
SELECT 
    query,
    calls,
    total_time,
    mean_time,
    rows
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;

-- 查看表大小
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- 查看索引使用情况
SELECT 
    schemaname,
    tablename,
    indexname,
    idx_scan,
    idx_tup_read,
    idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
```

### 8.2 性能优化建议

1. **索引优化**：
   - 为经常查询的字段添加索引
   - 定期分析索引使用情况
   - 删除未使用的索引

2. **查询优化**：
   - 使用EXPLAIN分析查询计划
   - 避免N+1查询问题
   - 使用适当的JOIN类型

3. **连接池配置**：
   ```javascript
   const supabase = createClient(supabaseUrl, supabaseKey, {
     db: {
       schema: 'public',
     },
     auth: {
       autoRefreshToken: true,
       persistSession: true,
       detectSessionInUrl: true
     },
     realtime: {
       params: {
         eventsPerSecond: 10
       }
     }
   })
   ```

## 9. 安全最佳实践

### 9.1 数据安全

1. **行级安全策略**：确保所有表都启用RLS
2. **API密钥管理**：
   - 前端只使用anon key
   - 后端使用service key
   - 定期轮换密钥

3. **数据验证**：
   ```sql
   -- 添加数据验证约束
   ALTER TABLE users ADD CONSTRAINT valid_phone 
       CHECK (phone ~ '^1[3-9]\d{9}$');
   
   ALTER TABLE homework ADD CONSTRAINT valid_due_date 
       CHECK (due_date > created_at);
   ```

### 9.2 访问控制

```sql
-- 创建角色权限检查函数
CREATE OR REPLACE FUNCTION check_user_permission(required_role text)
RETURNS boolean
LANGUAGE plpgsql
SECURITY DEFINER
AS $$
DECLARE
    user_role text;
BEGIN
    SELECT role INTO user_role
    FROM users
    WHERE id = auth.uid()::uuid;
    
    RETURN user_role = required_role;
END;
$$;

-- 使用权限检查函数
CREATE POLICY "Only parents can create homework" ON homework
    FOR INSERT WITH CHECK (check_user_permission('parent'));
```

这个Supabase配置指南提供了完整的数据库设置、权限配置、性能优化和安全最佳实践，确保家庭作业管理平台的稳定运行和数据安全。