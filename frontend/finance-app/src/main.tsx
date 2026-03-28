import React from 'react'
import ReactDOM from 'react-dom/client'
import { renderWithQiankun, qiankunWindow } from 'vite-plugin-qiankun/dist/helper'
import App from './App'

let root: ReactDOM.Root | null = null

function render(props: any = {}) {
  const { container } = props
  const dom = container ? container.querySelector('#root') : document.getElementById('root')
  root = ReactDOM.createRoot(dom!)
  root.render(
    <React.StrictMode>
      <App />
    </React.StrictMode>
  )
}

renderWithQiankun({
  mount(props) {
    console.log('finance-app mount', props)
    render(props)
  },
  bootstrap() {
    console.log('finance-app bootstrap')
  },
  unmount(props: any) {
    console.log('finance-app unmount', props)
    root?.unmount()
    root = null
  },
})

if (!qiankunWindow.__POWERED_BY_QIANKUN__) {
  render()
}
