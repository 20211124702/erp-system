import { useEffect } from 'react'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { Layout, Menu, Avatar, Dropdown, Badge } from 'antd'
import {
  HomeOutlined,
  DollarOutlined,
  TeamOutlined,
  ShoppingOutlined,
  SettingOutlined,
  UserOutlined,
  BellOutlined,
  LogoutOutlined,
} from '@ant-design/icons'
import { useUserStore } from '../store/userStore'
import './MainLayout.scss'

const { Header, Sider, Content } = Layout

const menuItems = [
  {
    key: '/',
    icon: <HomeOutlined />,
    label: '首页',
  },
  {
    key: '/finance',
    icon: <DollarOutlined />,
    label: '财务管理',
  },
  {
    key: '/hr',
    icon: <TeamOutlined />,
    label: '人力资源',
  },
  {
    key: '/scm',
    icon: <ShoppingOutlined />,
    label: '供应链',
  },
  {
    key: '/settings',
    icon: <SettingOutlined />,
    label: '系统设置',
  },
]

function MainLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const { user, logout, isLoggedIn } = useUserStore()

  useEffect(() => {
    if (!isLoggedIn) {
      navigate('/login')
    }
  }, [isLoggedIn, navigate])

  const handleMenuClick = ({ key }: { key: string }) => {
    navigate(key)
  }

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: '个人中心',
    },
    {
      key: 'settings',
      icon: <SettingOutlined />,
      label: '账号设置',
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

  return (
    <Layout className="main-layout">
      <Sider trigger={null} collapsible theme="light">
        <div className="logo">
          <h2>ERP系统</h2>
        </div>
        <Menu
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={handleMenuClick}
        />
      </Sider>
      <Layout>
        <Header className="header">
          <div className="header-right">
            <Badge count={5} size="small">
              <BellOutlined className="notification-icon" />
            </Badge>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <div className="user-info">
                <Avatar icon={<UserOutlined />} />
                <span className="username">{user?.realName || '用户'}</span>
              </div>
            </Dropdown>
          </div>
        </Header>
        <Content className="content">
          {location.pathname === '/' ? (
            <Outlet />
          ) : (
            <div id="micro-app-container" />
          )}
        </Content>
      </Layout>
    </Layout>
  )
}

export default MainLayout
