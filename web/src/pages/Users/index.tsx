import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Table,
  Button,
  Input,
  Space,
  Popconfirm,
  message,
  Tag,
  Modal,
  Form,
  Select,
} from 'antd'
import {
  DeleteOutlined,
  ReloadOutlined,
  PlusOutlined,
  EditOutlined,
  KeyOutlined,
  MessageOutlined,
} from '@ant-design/icons'
import { userApi } from '../../api/user'
import { useAuthStore } from '../../store/authStore'
import type { User } from '../../types'
import './Users.css'

const roleColors: Record<'user' | 'admin', string> = {
  user: 'default',
  admin: 'red',
}

const roleTexts: Record<'user' | 'admin', string> = {
  user: '普通用户',
  admin: '管理员',
}

export default function Users() {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [keyword, setKeyword] = useState('')
  const [createModalVisible, setCreateModalVisible] = useState(false)
  const [editModalVisible, setEditModalVisible] = useState(false)
  const [resetPasswordModalVisible, setResetPasswordModalVisible] = useState(false)
  const [messagesModalVisible, setMessagesModalVisible] = useState(false)
  const [messagesPage, setMessagesPage] = useState(1)
  const [messagesPageSize, setMessagesPageSize] = useState(20)
  const [editingUser, setEditingUser] = useState<User | null>(null)
  const [createForm] = Form.useForm()
  const [editForm] = Form.useForm()
  const [resetPasswordForm] = Form.useForm()
  const queryClient = useQueryClient()
  const { user: currentUser } = useAuthStore()

  // 获取用户列表
  const { data, isLoading } = useQuery({
    queryKey: ['users', page, pageSize, keyword],
    queryFn: () => userApi.getUsers({ page, page_size: pageSize }),
  })

  // 创建用户
  const createMutation = useMutation({
    mutationFn: (data: Parameters<typeof userApi.createUser>[0]) => userApi.createUser(data),
    onSuccess: () => {
      message.success('创建用户成功')
      queryClient.invalidateQueries({ queryKey: ['users'] })
      setCreateModalVisible(false)
      createForm.resetFields()
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.message || err?.message || '创建用户失败')
    },
  })

  // 更新用户
  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Parameters<typeof userApi.updateUser>[1] }) =>
      userApi.updateUser(id, data),
    onSuccess: () => {
      message.success('更新用户成功')
      queryClient.invalidateQueries({ queryKey: ['users'] })
      setEditModalVisible(false)
      setEditingUser(null)
      editForm.resetFields()
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.message || err?.message || '更新用户失败')
    },
  })

  // 重置密码
  const resetPasswordMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: { password: string } }) =>
      userApi.resetPassword(id, data),
    onSuccess: () => {
      message.success('重置密码成功')
      queryClient.invalidateQueries({ queryKey: ['users'] })
      setResetPasswordModalVisible(false)
      setEditingUser(null)
      resetPasswordForm.resetFields()
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.message || err?.message || '重置密码失败')
    },
  })

  // 删除用户
  const deleteMutation = useMutation({
    mutationFn: (id: number) => userApi.deleteUser(id),
    onSuccess: () => {
      message.success('删除用户成功')
      queryClient.invalidateQueries({ queryKey: ['users'] })
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.message || err?.message || '删除用户失败')
    },
  })

  // 获取忘记密码留言列表
  const { data: messagesData, isLoading: messagesLoading } = useQuery({
    queryKey: ['password-reset-requests', messagesPage, messagesPageSize],
    queryFn: async () => {
      const result = await userApi.getPasswordResetRequests({ page: messagesPage, page_size: messagesPageSize })
      console.log('留言API返回:', result)
      console.log('留言列表:', result?.data?.list)
      return result
    },
    enabled: messagesModalVisible,
  })

  // 过滤用户列表
  const filteredUsers = data?.data?.list?.filter((user) => {
    if (!keyword) return true
    const lowerKeyword = keyword.toLowerCase()
    return (
      user.username.toLowerCase().includes(lowerKeyword) ||
      user.email?.toLowerCase().includes(lowerKeyword) ||
      roleTexts[user.role].includes(keyword)
    )
  }) || []

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '用户名',
      dataIndex: 'username',
      key: 'username',
      width: 150,
    },
    {
      title: '邮箱',
      dataIndex: 'email',
      key: 'email',
      width: 200,
      render: (email: string) => email || '-',
    },
    {
      title: '角色',
      dataIndex: 'role',
      key: 'role',
      width: 120,
      render: (role: 'user' | 'admin') => (
        <Tag color={roleColors[role]}>{roleTexts[role]}</Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (time: string) => (time ? new Date(time).toLocaleString('zh-CN') : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      render: (_: any, record: User) => {
        const isCurrentUser = currentUser?.id === record.id
        return (
          <Space>
            <Button
              size="small"
              icon={<EditOutlined />}
              onClick={() => {
                setEditingUser(record)
                editForm.setFieldsValue({
                  email: record.email,
                  role: record.role,
                })
                setEditModalVisible(true)
              }}
            >
              编辑
            </Button>
            <Button
              size="small"
              icon={<KeyOutlined />}
              onClick={() => {
                setEditingUser(record)
                resetPasswordForm.resetFields()
                setResetPasswordModalVisible(true)
              }}
            >
              重置密码
            </Button>
            {!isCurrentUser && (
              <Popconfirm
                title="确定要删除这个用户吗？删除后该用户的所有数据将被删除。"
                onConfirm={() => deleteMutation.mutate(record.id)}
                okText="确定"
                cancelText="取消"
              >
                <Button size="small" danger icon={<DeleteOutlined />}>
                  删除
                </Button>
              </Popconfirm>
            )}
          </Space>
        )
      },
    },
  ]

  return (
    <div className="page-shell page-shell--hidden users-page">
      <div className="page-toolbar">
        <Input.Search
          placeholder="搜索用户名、邮箱或角色"
          className="users-page__search"
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          allowClear
        />
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => {
            createForm.resetFields()
            setCreateModalVisible(true)
          }}
        >
          创建用户
        </Button>
        <Button
          icon={<ReloadOutlined />}
          onClick={() => {
            queryClient.invalidateQueries({ queryKey: ['users'] })
          }}
        >
          刷新
        </Button>
        <Button
          icon={<MessageOutlined />}
          onClick={() => {
            setMessagesPage(1)
            setMessagesPageSize(20)
            setMessagesModalVisible(true)
          }}
        >
          忘记密码留言
        </Button>
      </div>

      <div className="page-table-region">
        <Table
          columns={columns}
          dataSource={filteredUsers}
          loading={isLoading}
          rowKey="id"
          scroll={{ y: 'calc(100vh - 250px)' }}
          pagination={{
            current: page,
            pageSize: pageSize,
            total: data?.data?.total || 0,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 条`,
            onChange: (page, size) => {
              setPage(page)
              setPageSize(size)
            },
          }}
        />
      </div>

      {/* 创建用户弹窗 */}
      <Modal
        title="创建用户"
        open={createModalVisible}
        onCancel={() => {
          setCreateModalVisible(false)
          createForm.resetFields()
        }}
        onOk={() => {
          createForm.submit()
        }}
        confirmLoading={createMutation.isPending}
      >
        <Form
          form={createForm}
          layout="vertical"
          onFinish={(values) => {
            createMutation.mutate({
              username: values.username,
              password: values.password,
              email: values.email,
              role: values.role || 'user',
            })
          }}
        >
          <Form.Item
            name="username"
            label="用户名"
            rules={[
              { required: true, message: '请输入用户名' },
              { min: 3, max: 32, message: '用户名长度需在3-32字符之间' },
            ]}
          >
            <Input placeholder="请输入用户名" />
          </Form.Item>
          <Form.Item
            name="password"
            label="密码"
            rules={[
              { required: true, message: '请输入密码' },
              { min: 6, message: '密码长度至少6位' },
            ]}
          >
            <Input.Password placeholder="请输入密码" />
          </Form.Item>
          <Form.Item name="email" label="邮箱">
            <Input type="email" placeholder="请输入邮箱（可选）" />
          </Form.Item>
          <Form.Item name="role" label="角色" initialValue="user">
            <Select>
              <Select.Option value="user">普通用户</Select.Option>
              <Select.Option value="admin">管理员</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      {/* 编辑用户弹窗 */}
      <Modal
        title="编辑用户"
        open={editModalVisible}
        onCancel={() => {
          setEditModalVisible(false)
          setEditingUser(null)
          editForm.resetFields()
        }}
        onOk={() => {
          editForm.submit()
        }}
        confirmLoading={updateMutation.isPending}
      >
        <Form
          form={editForm}
          layout="vertical"
          onFinish={(values) => {
            if (editingUser) {
              updateMutation.mutate({
                id: editingUser.id,
                data: {
                  email: values.email,
                  role: values.role,
                },
              })
            }
          }}
        >
          <Form.Item label="用户名">
            <Input value={editingUser?.username} disabled />
          </Form.Item>
          <Form.Item name="email" label="邮箱">
            <Input type="email" placeholder="请输入邮箱" />
          </Form.Item>
          <Form.Item name="role" label="角色" rules={[{ required: true, message: '请选择角色' }]}>
            <Select>
              <Select.Option value="user">普通用户</Select.Option>
              <Select.Option value="admin">管理员</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      {/* 重置密码弹窗 */}
      <Modal
        title="重置密码"
        open={resetPasswordModalVisible}
        onCancel={() => {
          setResetPasswordModalVisible(false)
          setEditingUser(null)
          resetPasswordForm.resetFields()
        }}
        onOk={() => {
          resetPasswordForm.submit()
        }}
        confirmLoading={resetPasswordMutation.isPending}
      >
        <Form
          form={resetPasswordForm}
          layout="vertical"
          onFinish={(values) => {
            if (editingUser) {
              resetPasswordMutation.mutate({
                id: editingUser.id,
                data: {
                  password: values.password,
                },
              })
            }
          }}
        >
          <Form.Item label="用户名">
            <Input value={editingUser?.username} disabled />
          </Form.Item>
          <Form.Item
            name="password"
            label="新密码"
            rules={[
              { required: true, message: '请输入新密码' },
              { min: 6, message: '密码长度至少6位' },
            ]}
          >
            <Input.Password placeholder="请输入新密码" />
          </Form.Item>
          <Form.Item
            name="confirmPassword"
            label="确认密码"
            dependencies={['password']}
            rules={[
              { required: true, message: '请确认密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('password') === value) {
                    return Promise.resolve()
                  }
                  return Promise.reject(new Error('两次输入的密码不一致'))
                },
              }),
            ]}
          >
            <Input.Password placeholder="请再次输入密码" />
          </Form.Item>
          </Form>
        </Modal>

      {/* 忘记密码留言弹窗 */}
      <Modal
        title="忘记密码留言"
        open={messagesModalVisible}
        onCancel={() => {
          setMessagesModalVisible(false)
        }}
        footer={null}
        width={800}
      >
        <Table
          columns={[
            {
              title: 'ID',
              dataIndex: 'id',
              key: 'id',
              width: 80,
            },
            {
              title: '用户名',
              dataIndex: 'username',
              key: 'username',
              width: 120,
            },
            {
              title: '留言内容',
              dataIndex: 'message',
              key: 'message',
              ellipsis: true,
            },
            {
              title: '提交时间',
              dataIndex: 'created_at',
              key: 'created_at',
              width: 180,
              render: (time: string) => (time ? new Date(time).toLocaleString('zh-CN') : '-'),
            },
          ]}
          dataSource={messagesData?.data?.list || []}
          loading={messagesLoading}
          rowKey="id"
          locale={{
            emptyText: messagesLoading ? '加载中...' : '暂无留言',
          }}
          pagination={{
            current: messagesPage,
            pageSize: messagesPageSize,
            total: messagesData?.data?.total || 0,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 条`,
            onChange: (page, size) => {
              setMessagesPage(page)
              setMessagesPageSize(size)
            },
          }}
        />
      </Modal>
    </div>
  )
}
