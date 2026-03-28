import { useEffect } from 'react'
import { Routes, Route } from 'react-router-dom'
import { registerMicroApps, start } from 'qiankun'
import MainLayout from './layouts/MainLayout'
import Home from './pages/Home'
import Login from './pages/Login'
import Register from './pages/Register'
import './App.scss'

// 注册微应用
const apps = [
  {
    name: 'finance-app',
    entry: '//localhost:5174',
    container: '#micro-app-container',
    activeRule: '/finance',
  },
  {
    name: 'hr-app',
    entry: '//localhost:5175',
    container: '#micro-app-container',
    activeRule: '/hr',
  },
]

// 配置 Qiankun 启动选项
const qiankunConfig = {
  prefetch: false,
  sandbox: {
    experimentalStyleIsolation: true,
  },
  // 自定义获取模板，只过滤 React Refresh 内联脚本
  getTemplate: (tpl: string) => {
    // 只移除包含 @react-refresh 或 injectIntoGlobalHook 的内联脚本
    return tpl.replace(
      /<script[^>]*type="module"[^>]*>([\s\S]*?injectIntoGlobalHook[\s\S]*?)<\/script>/gi,
      ''
    )
  },
}

function App() {
  useEffect(() => {
    registerMicroApps(apps)
    start(qiankunConfig)
  }, [])

  return (
    <div className="app">
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="/*" element={<MainLayout />}>
          <Route index element={<Home />} />
        </Route>
      </Routes>
    </div>
  )
}

export default App
