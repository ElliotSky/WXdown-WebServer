import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Form, Input, Button, Card, message, Modal } from 'antd'
import { UserOutlined, LockOutlined } from '@ant-design/icons'
import { authApi } from '../../api/auth'
import { useAuthStore } from '../../store/authStore'
import './Login.css'

export default function Login() {
  const [loading, setLoading] = useState(false)
  const [registerMode, setRegisterMode] = useState(false)
  const [forgotVisible, setForgotVisible] = useState(false)
  const [forgotMessage, setForgotMessage] = useState('')
  const navigate = useNavigate()
  const { setAuth } = useAuthStore()

  const onFinish = async (values: { username: string; password: string; email?: string }) => {
    setLoading(true)
    try {
      const response = registerMode
        ? await authApi.register(values)
        : await authApi.login(values)
      if (response.code === 200 && response.data) {
        setAuth(
          response.data.token,
          response.data.refresh_token,
          response.data.user
        )
        if (registerMode) {
          message.success('注册并登录成功')
        } else {
          message.success('登录成功')
        }
        navigate('/')
      } else {
        if (!registerMode && response.code === 401) {
          message.error(response.message || '用户名或密码错误')
        } else {
          message.error(response.message || (registerMode ? '注册失败' : '登录失败'))
        }
      }
    } catch (error: any) {
      const errMsg =
        error?.message ||
        error?.msg ||
        error?.error_message ||
        error?.error?.message ||
        (typeof error === 'string' ? error : '')
      message.error(
        errMsg || (registerMode ? '注册失败，请检查输入信息' : '用户名或密码错误'),
      )
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <Card
        className="login-page__card"
        title={registerMode ? 'WXdown - 注册账号' : 'WXdown - 微信公众号文章离线保存'}
      >
        <Form
          name="login"
          onFinish={onFinish}
          autoComplete="off"
          size="large"
        >
          <Form.Item
            name="username"
            rules={[
              { required: true, message: '请输入用户名' },
              { min: 3, max: 32, message: '用户名长度需在3-32字符之间' },
            ]}
          >
            <Input
              prefix={<UserOutlined />}
              placeholder="用户名"
              autoComplete="username"
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[
              { required: true, message: '请输入密码' },
              { min: 6, message: '密码长度至少6位' },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder="密码"
              autoComplete={registerMode ? 'new-password' : 'current-password'}
            />
          </Form.Item>

          <Form.Item>
            <Button type="primary" htmlType="submit" block loading={loading}>
              {registerMode ? '注册并登录' : '登录'}
            </Button>
          </Form.Item>

          <Form.Item className="login-page__toggle">
            <Button
              type="link"
              block
              onClick={() => setRegisterMode(!registerMode)}
            >
              {registerMode ? '已有账号？返回登录' : '还没有账号？点击注册'}
            </Button>
          </Form.Item>

          {!registerMode && (
            <Form.Item className="login-page__forgot">
              <Button
                type="link"
                block
                onClick={() => setForgotVisible(true)}
              >
                忘记密码？
              </Button>
            </Form.Item>
          )}
        </Form>
      </Card>

      <Modal
        title="忘记密码 - 留言给管理员"
        open={forgotVisible}
        onCancel={() => setForgotVisible(false)}
        onOk={async () => {
          const text = forgotMessage.trim()
          if (!text) {
            message.error('留言不能为空')
            return
          }
          if (Array.from(text).length > 100) {
            message.error('留言内容不能超过100字')
            return
          }
          try {
            const res = await authApi.forgotPassword(text)
            if (res.code === 200) {
              message.success('留言已提交')
              setForgotVisible(false)
              setForgotMessage('')
            } else {
              message.error(res.message || '提交失败')
            }
          } catch (e: any) {
            message.error(e?.message || '提交失败')
          }
        }}
        okText="提交留言"
        cancelText="取消"
      >
        <p className="login-page__hint">
          请在 100 字以内尽量详细描述：
          <br />
          - 您的用户名 / 能联系到您的方式（邮箱等）
          <br />
          - 您存过的文章标题或公众号，用于确认号主身份
        </p>
        <Input.TextArea
          rows={4}
          maxLength={100}
          showCount
          value={forgotMessage}
          onChange={(e) => setForgotMessage(e.target.value)}
          placeholder="例如：我的用户名是 xxx，我的邮箱是 xxx@example.com，之前主要存了公众号「XXX」的文章……（最多100字）"
        />
      </Modal>
    </div>
  )
}
