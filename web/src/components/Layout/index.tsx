import { useState } from 'react'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { Layout as AntLayout, Menu, Avatar, Dropdown, message } from 'antd'
import {
  DashboardOutlined,
  FileTextOutlined,
  DownloadOutlined,
  UnorderedListOutlined,
  LogoutOutlined,
  UserOutlined,
  TeamOutlined,
} from '@ant-design/icons'
import { useAuthStore } from '../../store/authStore'
import './Layout.css'

const { Header, Sider, Content } = AntLayout

export default function Layout() {
  const [collapsed, setCollapsed] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const { user, clearAuth } = useAuthStore()

  const handleMenuClick = ({ key }: { key: string }) => {
    navigate(key)
  }

  const handleLogout = () => {
    clearAuth()
    message.success('已退出登录')
    navigate('/login')
  }

  // 构建菜单项（根据用户角色动态显示）
  const menuItems = [
    {
      key: '/',
      icon: <DashboardOutlined />,
      label: '仪表盘',
    },
    {
      key: '/articles',
      icon: <FileTextOutlined />,
      label: '文章管理',
    },
    {
      key: '/download',
      icon: <DownloadOutlined />,
      label: '下载文章',
    },
    {
      key: '/tasks',
      icon: <UnorderedListOutlined />,
      label: '任务列表',
    },
    // 仅管理员可见
    ...(user?.role === 'admin'
      ? [
          {
            key: '/users',
            icon: <TeamOutlined />,
            label: '用户管理',
          },
        ]
      : []),
  ]

  const userMenuItems = [
    {
      key: 'user',
      label: (
        <div className="app-layout__user-menu-meta">
          <div>用户名: {user?.username}</div>
          <div className="app-layout__user-menu-role">角色: {user?.role}</div>
        </div>
      ),
      disabled: true,
    },
    {
      type: 'divider' as const,
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ]

  // 判断是否是仪表盘页面
  const isDashboard = location.pathname === '/'

  return (
    <AntLayout className="app-layout__root">
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed}>
        <div className="app-layout__logo">
          <h2 className="app-layout__logo-title">
            {collapsed ? 'WX' : 'WXdown'}
          </h2>
        </div>
        <Menu
          theme="dark"
          selectedKeys={[location.pathname]}
          mode="inline"
          items={menuItems}
          onClick={handleMenuClick}
        />
      </Sider>
      <AntLayout className="app-layout__main">
        {isDashboard && (
          <Header className="app-layout__header">
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <div className="app-layout__user-trigger">
                <Avatar icon={<UserOutlined />} />
                <span>{user?.username}</span>
              </div>
            </Dropdown>
          </Header>
        )}
        <Content className={`app-layout__content ${isDashboard ? 'app-layout__content--dashboard' : 'app-layout__content--page'}`}>
          <Outlet />
        </Content>
      </AntLayout>
    </AntLayout>
  )
}

