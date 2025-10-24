<template>
  <div class="test-tools">
    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>钉钉推送测试</span>
          </template>
          <el-form :model="dingtalkForm" label-width="100px">
            <el-form-item label="测试消息">
              <el-input
                v-model="dingtalkForm.message"
                type="textarea"
                :rows="4"
                placeholder="输入要发送的测试消息"
              />
            </el-form-item>
            <el-form-item>
              <el-button
                type="primary"
                @click="testDingTalk"
                :loading="dingtalkLoading"
              >
                <el-icon><Promotion /></el-icon>
                发送测试消息
              </el-button>
            </el-form-item>
          </el-form>
          <el-alert
            v-if="dingtalkResult"
            :title="dingtalkResult.title"
            :type="dingtalkResult.type"
            :closable="false"
            style="margin-top: 15px"
          >
            {{ dingtalkResult.message }}
          </el-alert>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <span>MQTT连接测试</span>
          </template>
          <el-form :model="mqttForm" label-width="100px">
            <el-form-item label="Broker">
              <el-input v-model="mqttForm.broker" placeholder="留空使用配置中的值" />
            </el-form-item>
            <el-form-item label="端口">
              <el-input-number v-model="mqttForm.port" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="用户名">
              <el-input v-model="mqttForm.username" placeholder="留空使用配置中的值" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input
                v-model="mqttForm.password"
                type="password"
                show-password
                placeholder="留空使用配置中的值"
              />
            </el-form-item>
            <el-form-item>
              <el-button
                type="primary"
                @click="testMQTT"
                :loading="mqttLoading"
              >
                <el-icon><Connection /></el-icon>
                测试连接
              </el-button>
            </el-form-item>
          </el-form>
          <el-alert
            v-if="mqttResult"
            :title="mqttResult.title"
            :type="mqttResult.type"
            :closable="false"
            style="margin-top: 15px"
          >
            {{ mqttResult.message }}
          </el-alert>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header>
            <span>测试说明</span>
          </template>
          <el-descriptions :column="1" border>
            <el-descriptions-item label="钉钉测试">
              发送一条测试消息到配置的钉钉机器人，验证AccessToken和Secret是否正确。
            </el-descriptions-item>
            <el-descriptions-item label="MQTT测试">
              测试MQTT连接参数是否正确。可以使用配置中的值，也可以输入新的值进行测试。
            </el-descriptions-item>
            <el-descriptions-item label="注意事项">
              测试功能仅用于验证配置是否正确，不会影响实际的消息处理流程。
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import api from '@/api'
import { ElMessage } from 'element-plus'

const dingtalkLoading = ref(false)
const mqttLoading = ref(false)
const dingtalkResult = ref(null)
const mqttResult = ref(null)

const dingtalkForm = reactive({
  message: '这是一条来自Android SMS Client的测试消息'
})

const mqttForm = reactive({
  broker: '',
  port: null,
  username: '',
  password: ''
})

async function testDingTalk() {
  if (!dingtalkForm.message.trim()) {
    ElMessage.warning('请输入测试消息')
    return
  }

  dingtalkLoading.value = true
  dingtalkResult.value = null

  try {
    const response = await api.post('/api/test/dingtalk', {
      message: dingtalkForm.message
    })

    dingtalkResult.value = {
      type: 'success',
      title: '测试成功',
      message: response.data.message
    }
    ElMessage.success('钉钉推送测试成功')
  } catch (error) {
    dingtalkResult.value = {
      type: 'error',
      title: '测试失败',
      message: error.response?.data?.error || '未知错误'
    }
    ElMessage.error('钉钉推送测试失败')
  } finally {
    dingtalkLoading.value = false
  }
}

async function testMQTT() {
  mqttLoading.value = true
  mqttResult.value = null

  try {
    const response = await api.post('/api/test/mqtt', mqttForm)

    mqttResult.value = {
      type: 'success',
      title: '测试通过',
      message: response.data.message + '\n连接: ' + response.data.connection
    }
    ElMessage.success('MQTT参数验证通过')
  } catch (error) {
    mqttResult.value = {
      type: 'error',
      title: '测试失败',
      message: error.response?.data?.error || '未知错误'
    }
    ElMessage.error('MQTT测试失败')
  } finally {
    mqttLoading.value = false
  }
}
</script>

<style scoped>
.test-tools {
  height: calc(100vh - 140px);
  overflow-y: auto;
}
</style>

