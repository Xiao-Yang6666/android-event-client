<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#1890ff"><Message /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_messages || 0 }}</div>
              <div class="stat-label">总消息数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#52c41a"><Key /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.verification_codes || 0 }}</div>
              <div class="stat-label">验证码数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" :color="mqttConnected ? '#52c41a' : '#ff4d4f'">
              <component :is="mqttConnected ? 'Link' : 'Close'" />
            </el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ mqttConnected ? '已连接' : '未连接' }}</div>
              <div class="stat-label">MQTT状态</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#faad14"><Clock /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ formatUptime(systemStatus.uptime) }}</div>
              <div class="stat-label">运行时长</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>系统信息</span>
          </template>
          <el-descriptions :column="1" border>
            <el-descriptions-item label="版本">{{ systemStatus.version }}</el-descriptions-item>
            <el-descriptions-item label="Go版本">{{ systemStatus.go_version }}</el-descriptions-item>
            <el-descriptions-item label="系统">{{ systemStatus.os }} / {{ systemStatus.arch }}</el-descriptions-item>
            <el-descriptions-item label="内存使用">{{ systemStatus.memory_usage }} MB</el-descriptions-item>
            <el-descriptions-item label="协程数">{{ systemStatus.num_goroutine }}</el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
      
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>快捷入口</span>
          </template>
          <el-row :gutter="16">
            <el-col :span="12" v-for="item in shortcuts" :key="item.path" style="margin-bottom: 16px">
              <div class="shortcut-item" @click="$router.push(item.path)">
                <div class="shortcut-icon" :style="{ background: item.color }">
                  <el-icon :size="24"><component :is="item.icon" /></el-icon>
                </div>
                <div class="shortcut-info">
                  <div class="shortcut-title">{{ item.title }}</div>
                  <div class="shortcut-desc">{{ item.desc }}</div>
                </div>
              </div>
            </el-col>
          </el-row>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import api from '@/api'

const stats = ref({})
const systemStatus = ref({
  version: '-',
  go_version: '-',
  os: '-',
  arch: '-',
  uptime: 0,
  memory_usage: 0,
  num_goroutine: 0
})
const mqttConnected = ref(false)
let refreshTimer = null

const shortcuts = [
  {
    path: '/config',
    icon: 'Setting',
    title: '配置管理',
    desc: '编辑系统配置',
    color: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)'
  },
  {
    path: '/logs',
    icon: 'Document',
    title: '日志查看',
    desc: '查看历史日志',
    color: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)'
  },
  {
    path: '/statistics',
    icon: 'DataAnalysis',
    title: '统计报表',
    desc: '数据分析图表',
    color: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)'
  },
  {
    path: '/test',
    icon: 'Tools',
    title: '测试工具',
    desc: '功能测试',
    color: 'linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)'
  }
]

onMounted(() => {
  loadData()
  refreshTimer = setInterval(loadData, 5000)
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }
})

async function loadData() {
  try {
    const [statsRes, statusRes] = await Promise.all([
      api.get('/api/stats'),
      api.get('/api/system/status')
    ])
    stats.value = statsRes.data.stats
    systemStatus.value = statusRes.data.status
    mqttConnected.value = statusRes.data.status.mqtt_connected
  } catch (error) {
    console.error('加载数据失败:', error)
  }
}

function formatUptime(seconds) {
  if (!seconds) return '0秒'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  
  if (days > 0) return `${days}天${hours}小时`
  if (hours > 0) return `${hours}小时${minutes}分钟`
  return `${minutes}分钟`
}
</script>

<style scoped>
.dashboard {
  padding: 0;
}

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

.empty-message {
  text-align: center;
  padding: 40px 0;
  color: #999;
}

.shortcut-item {
  display: flex;
  align-items: center;
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.shortcut-item:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.shortcut-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  margin-right: 12px;
  flex-shrink: 0;
}

.shortcut-info {
  flex: 1;
  min-width: 0;
}

.shortcut-title {
  font-size: 14px;
  font-weight: 600;
  color: #333;
  margin-bottom: 4px;
}

.shortcut-desc {
  font-size: 12px;
  color: #999;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>

