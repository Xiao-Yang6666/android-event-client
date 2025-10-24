<template>
  <div class="statistics">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>统计报表</span>
          <el-button @click="loadStats">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <div v-loading="loading">
        <el-row :gutter="20">
          <el-col :span="8">
            <el-statistic title="总消息数" :value="stats.total_messages || 0" />
          </el-col>
          <el-col :span="8">
            <el-statistic title="验证码数" :value="stats.verification_codes || 0" />
          </el-col>
          <el-col :span="8">
            <el-statistic title="最后更新" :value="formatTime(stats.last_updated)" />
          </el-col>
        </el-row>

        <el-row :gutter="20" style="margin-top: 30px">
          <el-col :span="12">
            <div class="chart-container">
              <h3>消息类型分布</h3>
              <div ref="typeChartRef" class="chart"></div>
            </div>
          </el-col>
          <el-col :span="12">
            <div class="chart-container">
              <h3>小时分布</h3>
              <div ref="hourChartRef" class="chart"></div>
            </div>
          </el-col>
        </el-row>

        <el-row :gutter="20" style="margin-top: 30px">
          <el-col :span="12">
            <div class="chart-container">
              <h3>TOP 10 发送方</h3>
              <div ref="senderChartRef" class="chart"></div>
            </div>
          </el-col>
          <el-col :span="12">
            <div class="chart-container">
              <h3>每日消息统计</h3>
              <div ref="dailyChartRef" class="chart"></div>
            </div>
          </el-col>
        </el-row>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import api from '@/api'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'

const loading = ref(false)
const stats = ref({})
const typeChartRef = ref(null)
const hourChartRef = ref(null)
const senderChartRef = ref(null)
const dailyChartRef = ref(null)
let typeChart = null
let hourChart = null
let senderChart = null
let dailyChart = null

onMounted(() => {
  loadStats()
})

onUnmounted(() => {
  if (typeChart) typeChart.dispose()
  if (hourChart) hourChart.dispose()
  if (senderChart) senderChart.dispose()
  if (dailyChart) dailyChart.dispose()
})

async function loadStats() {
  loading.value = true
  try {
    const response = await api.get('/api/stats')
    stats.value = response.data.stats
    await nextTick()
    renderCharts()
  } catch (error) {
    ElMessage.error('加载统计数据失败')
  } finally {
    loading.value = false
  }
}

function renderCharts() {
  renderTypeChart()
  renderHourChart()
  renderSenderChart()
  renderDailyChart()
}

function renderTypeChart() {
  if (!typeChartRef.value) return
  
  if (typeChart) {
    typeChart.dispose()
  }
  
  typeChart = echarts.init(typeChartRef.value)
  
  const data = Object.entries(stats.value.messages_by_type || {}).map(([name, value]) => ({
    name,
    value
  }))
  
  if (data.length === 0) {
    // 显示空数据提示
    typeChart.setOption({
      title: {
        text: '暂无数据',
        left: 'center',
        top: 'center',
        textStyle: {
          color: '#999',
          fontSize: 14
        }
      }
    })
  } else {
    typeChart.setOption({
      tooltip: {
        trigger: 'item'
      },
      series: [
        {
          type: 'pie',
          radius: '60%',
          data,
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)'
            }
          }
        }
      ]
    })
  }
}

function renderHourChart() {
  if (!hourChartRef.value) return
  
  if (hourChart) {
    hourChart.dispose()
  }
  
  hourChart = echarts.init(hourChartRef.value)
  
  const hours = Array.from({ length: 24 }, (_, i) => i.toString().padStart(2, '0'))
  const data = hours.map(hour => stats.value.hourly_distribution?.[hour] || 0)
  
  const hasData = data.some(v => v > 0)
  
  if (!hasData) {
    hourChart.setOption({
      title: {
        text: '暂无数据',
        left: 'center',
        top: 'center',
        textStyle: {
          color: '#999',
          fontSize: 14
        }
      }
    })
  } else {
    hourChart.setOption({
      tooltip: {
        trigger: 'axis'
      },
      xAxis: {
        type: 'category',
        data: hours.map(h => h + ':00')
      },
      yAxis: {
        type: 'value'
      },
      series: [
        {
          type: 'bar',
          data,
          itemStyle: {
            color: '#1890ff'
          }
        }
      ]
    })
  }
}

function renderSenderChart() {
  if (!senderChartRef.value) return
  
  if (senderChart) {
    senderChart.dispose()
  }
  
  senderChart = echarts.init(senderChartRef.value)
  
  const topSenders = stats.value.top_senders || []
  const data = topSenders.map(item => item.count)
  const senders = topSenders.map(item => item.sender)
  
  if (topSenders.length === 0) {
    senderChart.setOption({
      title: {
        text: '暂无数据',
        left: 'center',
        top: 'center',
        textStyle: {
          color: '#999',
          fontSize: 14
        }
      }
    })
  } else {
    senderChart.setOption({
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'shadow'
        }
      },
      xAxis: {
        type: 'value'
      },
      yAxis: {
        type: 'category',
        data: senders
      },
      series: [
        {
          type: 'bar',
          data,
          itemStyle: {
            color: '#52c41a'
          }
        }
      ]
    })
  }
}

function renderDailyChart() {
  if (!dailyChartRef.value) return
  
  if (dailyChart) {
    dailyChart.dispose()
  }
  
  dailyChart = echarts.init(dailyChartRef.value)
  
  const dailyStats = stats.value.daily_stats || {}
  const dates = Object.keys(dailyStats).sort().slice(-30) // 最近30天
  const totals = dates.map(date => dailyStats[date].total_messages)
  const codes = dates.map(date => dailyStats[date].verification_codes)
  
  if (dates.length === 0) {
    dailyChart.setOption({
      title: {
        text: '暂无数据',
        left: 'center',
        top: 'center',
        textStyle: {
          color: '#999',
          fontSize: 14
        }
      }
    })
  } else {
    dailyChart.setOption({
      tooltip: {
        trigger: 'axis'
      },
      legend: {
        data: ['总消息', '验证码']
      },
      xAxis: {
        type: 'category',
        data: dates,
        axisLabel: {
          rotate: 45
        }
      },
      yAxis: {
        type: 'value'
      },
      series: [
        {
          name: '总消息',
          type: 'line',
          data: totals,
          smooth: true
        },
        {
          name: '验证码',
          type: 'line',
          data: codes,
          smooth: true
        }
      ]
    })
  }
}

function formatTime(time) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style scoped>
.statistics {
  height: calc(100vh - 140px);
  overflow-y: auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-container {
  background: #fff;
  border: 1px solid #e8e8e8;
  border-radius: 4px;
  padding: 20px;
}

.chart-container h3 {
  margin: 0 0 15px;
  font-size: 16px;
  color: #333;
}

.chart {
  height: 300px;
}
</style>

