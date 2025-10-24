<template>
  <div class="message-viewer">
    <!-- 统计卡片 -->
    <el-row :gutter="20" style="margin-bottom: 20px">
      <el-col :span="8">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#1890ff"><Message /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total || 0 }}</div>
              <div class="stat-label">总消息数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="8">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#52c41a"><Calendar /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.today || 0 }}</div>
              <div class="stat-label">今日消息</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="8">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#faad14"><Key /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.verification || 0 }}</div>
              <div class="stat-label">验证码数</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 筛选和表格卡片 -->
    <el-card class="main-card">
      <template #header>
        <div class="card-header">
          <span>消息列表</span>
          <el-button @click="handleReset">
            <el-icon><Refresh /></el-icon>
            重置筛选
          </el-button>
        </div>
      </template>

      <el-form :inline="true" :model="filterForm" class="filter-form">
        <el-form-item label="关键词">
          <el-input 
            v-model="filterForm.keyword" 
            placeholder="搜索内容" 
            clearable
            @keyup.enter="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>

        <el-form-item label="发送方">
          <el-input 
            v-model="filterForm.sender" 
            placeholder="发送方名称" 
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>

        <el-form-item label="类型">
          <el-select v-model="filterForm.smsType" placeholder="全部类型" clearable>
            <el-option label="全部" value="" />
            <el-option label="验证码" value="VERIFICATION_CODE" />
            <el-option label="通知" value="NOTIFICATION" />
            <el-option label="营销" value="MARKETING" />
            <el-option label="其他" value="OTHER" />
          </el-select>
        </el-form-item>

        <el-form-item label="日期范围">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            @change="handleDateChange"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
        </el-form-item>
      </el-form>

      <el-divider style="margin: 20px 0" />
      <el-table 
        :data="messages" 
        v-loading="loading" 
        stripe 
        border
        :height="tableHeight"
        style="width: 100%"
      >
        <el-table-column prop="id" label="ID" width="70" align="center" />
        
        <el-table-column prop="sender" label="发送方" width="180">
          <template #default="{ row }">
            <el-tag>{{ row.sender }}</el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="sms_type" label="类型" width="130" align="center">
          <template #default="{ row }">
            <el-tag 
              :type="getTypeColor(row.sms_type)"
              effect="dark"
            >
              {{ getTypeName(row.sms_type) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="content" label="内容" min-width="300">
          <template #default="{ row }">
            <div class="content-cell">
              {{ row.content }}
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="verification_code" label="验证码" width="100" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.verification_code" type="danger" effect="dark">
              {{ row.verification_code }}
            </el-tag>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>

        <el-table-column prop="received_at" label="接收时间" width="180" align="center">
          <template #default="{ row }">
            <div>
              <el-icon><Clock /></el-icon>
              {{ row.received_at }}
            </div>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="100" align="center" fixed="right">
          <template #default="{ row }">
            <el-button 
              link 
              type="primary" 
              size="small"
              @click="handleCopy(row)"
            >
              <el-icon><DocumentCopy /></el-icon>
              复制
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import api from '@/api'

// 统计数据
const stats = reactive({
  total: 0,
  today: 0,
  verification: 0
})

// 筛选表单
const filterForm = reactive({
  keyword: '',
  sender: '',
  smsType: '',
  startDate: '',
  endDate: ''
})

// 日期范围
const dateRange = ref([])

// 消息列表
const messages = ref([])
const loading = ref(false)

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 表格高度
const tableHeight = computed(() => {
  return window.innerHeight - 480
})

// 页面加载时
onMounted(() => {
  loadStats()
  loadMessages()
})

// 加载统计数据
async function loadStats() {
  try {
    const response = await api.get('/api/messages/stats')
    Object.assign(stats, response.data)
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

// 加载消息列表
async function loadMessages() {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.pageSize,
      ...filterForm
    }
    
    const response = await api.get('/api/messages', { params })
    messages.value = response.data.messages || []
    pagination.total = response.data.total || 0
  } catch (error) {
    ElMessage.error('加载消息列表失败')
    messages.value = []
  } finally {
    loading.value = false
  }
}

// 处理搜索
function handleSearch() {
  pagination.page = 1
  loadMessages()
}

// 处理重置
function handleReset() {
  filterForm.keyword = ''
  filterForm.sender = ''
  filterForm.smsType = ''
  filterForm.startDate = ''
  filterForm.endDate = ''
  dateRange.value = []
  pagination.page = 1
  loadMessages()
}

// 处理日期变化
function handleDateChange(dates) {
  if (dates && dates.length === 2) {
    filterForm.startDate = dates[0]
    filterForm.endDate = dates[1]
  } else {
    filterForm.startDate = ''
    filterForm.endDate = ''
  }
}

// 处理分页变化
function handlePageChange(page) {
  pagination.page = page
  loadMessages()
}

// 处理每页大小变化
function handleSizeChange(size) {
  pagination.pageSize = size
  pagination.page = 1
  loadMessages()
}

// 复制内容
async function handleCopy(row) {
  try {
    let text = row.content
    if (row.verification_code) {
      text = row.verification_code
    }
    
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

// 获取类型名称
function getTypeName(type) {
  const typeMap = {
    'VERIFICATION_CODE': '验证码',
    'NOTIFICATION': '通知',
    'MARKETING': '营销',
    'OTHER': '其他'
  }
  return typeMap[type] || type
}

// 获取类型颜色
function getTypeColor(type) {
  const colorMap = {
    'VERIFICATION_CODE': 'danger',
    'NOTIFICATION': 'success',
    'MARKETING': 'warning',
    'OTHER': 'info'
  }
  return colorMap[type] || 'info'
}
</script>

<style scoped>
.message-viewer {
  padding: 0;
}

/* 统计卡片样式 - 与Dashboard统一 */
.stat-card {
  cursor: default;
}

.stat-content {
  display: flex;
  align-items: center;
}

.stat-icon {
  font-size: 48px;
  margin-right: 20px;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

/* 主卡片 */
.main-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

/* 筛选表单 */
.filter-form {
  margin: 0;
}

.filter-form :deep(.el-form-item) {
  margin-bottom: 0;
}

.content-cell {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  line-height: 1.5;
}

.text-muted {
  color: #999;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

:deep(.el-table) {
  font-size: 14px;
}

:deep(.el-table th) {
  background-color: #f5f7fa;
  font-weight: bold;
}

:deep(.el-table__body-wrapper) {
  overflow-y: auto;
}
</style>
