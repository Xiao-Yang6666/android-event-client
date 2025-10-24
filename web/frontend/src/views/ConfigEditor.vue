<template>
  <div class="config-editor">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>配置管理</span>
          <div>
            <el-button type="primary" @click="handleSave" :loading="saving">
              <el-icon><Select /></el-icon>
              保存配置
            </el-button>
            <el-button @click="loadConfig">
              <el-icon><Refresh /></el-icon>
              重新加载
            </el-button>
          </div>
        </div>
      </template>

      <el-tabs v-model="activeTab" v-loading="loading">
        <el-tab-pane label="MQTT配置" name="mqtt">
          <el-form :model="config.mqtt" label-width="150px">
            <el-form-item label="Broker地址">
              <el-input v-model="config.mqtt.broker" />
            </el-form-item>
            <el-form-item label="端口">
              <el-input-number v-model="config.mqtt.port" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="客户端ID">
              <el-input v-model="config.mqtt.client_id" />
            </el-form-item>
            <el-form-item label="用户名">
              <el-input v-model="config.mqtt.username" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input v-model="config.mqtt.password" type="password" show-password />
            </el-form-item>
            <el-form-item label="主题">
              <el-input v-model="config.mqtt.topic" />
            </el-form-item>
            <el-form-item label="QoS">
              <el-select v-model="config.mqtt.qos">
                <el-option label="0 - 最多一次" :value="0" />
                <el-option label="1 - 至少一次" :value="1" />
                <el-option label="2 - 仅一次" :value="2" />
              </el-select>
            </el-form-item>
            <el-form-item label="使用TLS">
              <el-switch v-model="config.mqtt.use_tls" />
            </el-form-item>
            <el-form-item label="跳过证书验证">
              <el-switch v-model="config.mqtt.skip_verify" />
              <div class="form-tip">仅用于测试，生产环境不建议启用</div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="处理器配置" name="handlers">
          <el-collapse>
            <el-collapse-item title="验证码处理器" name="verification">
              <el-form :model="config.handlers.verification_code" label-width="150px">
                <el-form-item label="启用">
                  <el-switch v-model="config.handlers.verification_code.enabled" />
                </el-form-item>
                <el-form-item label="复制到剪贴板">
                  <el-switch v-model="config.handlers.verification_code.clipboard" />
                </el-form-item>
              </el-form>
            </el-collapse-item>

            <el-collapse-item title="日志处理器" name="logger">
              <el-form :model="config.handlers.logger" label-width="150px">
                <el-form-item label="启用">
                  <el-switch v-model="config.handlers.logger.enabled" />
                </el-form-item>
                <el-form-item label="日志目录">
                  <el-input v-model="config.handlers.logger.directory" />
                </el-form-item>
                <el-form-item label="JSON格式">
                  <el-switch v-model="config.handlers.logger.json_format" />
                </el-form-item>
              </el-form>
            </el-collapse-item>

            <el-collapse-item title="统计处理器" name="statistics">
              <el-form :model="config.handlers.statistics" label-width="150px">
                <el-form-item label="启用">
                  <el-switch v-model="config.handlers.statistics.enabled" />
                </el-form-item>
                <el-form-item label="统计目录">
                  <el-input v-model="config.handlers.statistics.directory" />
                </el-form-item>
                <el-form-item label="保存间隔(秒)">
                  <el-input-number v-model="config.handlers.statistics.save_interval" :min="60" />
                </el-form-item>
              </el-form>
            </el-collapse-item>

            <el-collapse-item title="通知处理器" name="notification">
              <el-form :model="config.handlers.notification" label-width="180px">
                <el-form-item label="启用">
                  <el-switch v-model="config.handlers.notification.enabled" />
                </el-form-item>
                <el-form-item label="Windows系统通知">
                  <el-switch v-model="config.handlers.notification.show_in_windows" />
                </el-form-item>
                <el-form-item label="Linux钉钉推送">
                  <el-switch v-model="config.handlers.notification.use_dingtalk_in_linux" />
                </el-form-item>
                <el-form-item label="通知内容最大长度">
                  <el-input-number v-model="config.handlers.notification.max_content_length" :min="50" />
                </el-form-item>
              </el-form>
            </el-collapse-item>
          </el-collapse>
        </el-tab-pane>

        <el-tab-pane label="钉钉配置" name="dingtalk">
          <el-form :model="config.dingtalk" label-width="150px">
            <el-form-item label="启用">
              <el-switch v-model="config.dingtalk.enabled" />
            </el-form-item>
            <el-form-item label="Access Token">
              <el-input v-model="config.dingtalk.access_token" type="textarea" :rows="3" />
            </el-form-item>
            <el-form-item label="Secret">
              <el-input v-model="config.dingtalk.secret" type="textarea" :rows="3" />
            </el-form-item>
            <el-form-item label="@手机号列表">
              <el-select v-model="config.dingtalk.at_mobiles" multiple allow-create filterable placeholder="输入手机号后回车">
                <el-option
                  v-for="item in config.dingtalk.at_mobiles"
                  :key="item"
                  :label="item"
                  :value="item"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="@所有人">
              <el-switch v-model="config.dingtalk.is_at_all" />
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="Web配置" name="web">
          <el-form :model="config.web" label-width="150px">
            <el-form-item label="启用Web服务">
              <el-switch v-model="config.web.enabled" />
            </el-form-item>
            <el-form-item label="端口">
              <el-input-number v-model="config.web.port" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="监听地址">
              <el-input v-model="config.web.host" placeholder="0.0.0.0或127.0.0.1" />
              <div class="form-tip">0.0.0.0允许局域网访问，127.0.0.1仅本机访问</div>
            </el-form-item>
            <el-form-item label="启用认证">
              <el-switch v-model="config.web.auth.enabled" />
            </el-form-item>
            <el-form-item label="用户名" v-if="config.web.auth.enabled">
              <el-input v-model="config.web.auth.username" />
            </el-form-item>
            <el-form-item label="密码" v-if="config.web.auth.enabled">
              <el-input v-model="config.web.auth.password" type="password" show-password />
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import api from '@/api'
import { ElMessage } from 'element-plus'

const activeTab = ref('mqtt')
const loading = ref(false)
const saving = ref(false)

const config = reactive({
  mqtt: {},
  handlers: {
    verification_code: {},
    logger: {},
    statistics: {},
    notification: {}
  },
  dingtalk: {},
  web: {
    auth: {}
  }
})

onMounted(() => {
  loadConfig()
})

async function loadConfig() {
  loading.value = true
  try {
    const response = await api.get('/api/config')
    Object.assign(config, response.data.config)
  } catch (error) {
    ElMessage.error('加载配置失败')
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    await api.post('/api/config', config)
    ElMessage.success('配置保存成功，部分配置需要重启应用后生效')
  } catch (error) {
    ElMessage.error('保存配置失败')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.config-editor {
  height: calc(100vh - 140px);
  overflow-y: auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.form-tip {
  font-size: 12px;
  color: #999;
  margin-top: 5px;
}

:deep(.el-tabs__content) {
  height: calc(100vh - 300px);
  overflow-y: auto;
}
</style>

