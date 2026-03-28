import { Card, Statistic, Row, Col, Table, Tag } from 'antd'
import { ArrowUpOutlined, ArrowDownOutlined, DollarOutlined, WalletOutlined, CreditCardOutlined, BankOutlined } from '@ant-design/icons'
import './App.css'

function App() {
  const columns = [
    {
      title: '项目',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '金额',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number) => `¥${amount.toLocaleString()}`,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const color = status === '已完成' ? 'green' : status === '进行中' ? 'blue' : 'orange'
        return <Tag color={color}>{status}</Tag>
      },
    },
    {
      title: '日期',
      dataIndex: 'date',
      key: 'date',
    },
  ]

  const data = [
    { key: '1', name: '销售收入', amount: 1250000, status: '已完成', date: '2024-03-20' },
    { key: '2', name: '采购支出', amount: 850000, status: '已完成', date: '2024-03-19' },
    { key: '3', name: '员工薪资', amount: 320000, status: '进行中', date: '2024-03-25' },
    { key: '4', name: '租金支出', amount: 45000, status: '已完成', date: '2024-03-01' },
  ]

  return (
    <div className="finance-app">
      <h2>财务管理</h2>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Card>
            <Statistic
              title="总收入"
              value={1250000}
              prefix={<ArrowUpOutlined />}
              suffix="¥"
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="总支出"
              value={850000}
              prefix={<ArrowDownOutlined />}
              suffix="¥"
              valueStyle={{ color: '#cf1322' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="净利润"
              value={400000}
              prefix="¥"
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="现金流"
              value={650000}
              prefix="¥"
            />
          </Card>
        </Col>
      </Row>

      <Card title="财务明细" extra={<a href="#">查看更多</a>}>
        <Table columns={columns} dataSource={data} pagination={false} />
      </Card>

      <Row gutter={16} style={{ marginTop: 24 }}>
        <Col span={8}>
          <Card title="账户余额">
            <div className="account-item">
              <BankOutlined /> 工商银行: ¥450,000
            </div>
            <div className="account-item">
              <CreditCardOutlined /> 支付宝: ¥125,000
            </div>
            <div className="account-item">
              <WalletOutlined /> 微信: ¥75,000
            </div>
          </Card>
        </Col>
        <Col span={8}>
          <Card title="待处理事项">
            <div className="todo-item">3笔发票待审核</div>
            <div className="todo-item">5笔报销待审批</div>
            <div className="todo-item">月度报表待生成</div>
          </Card>
        </Col>
        <Col span={8}>
          <Card title="快捷操作">
            <div className="quick-actions">
              <a href="#">新建报销</a>
              <a href="#">发票管理</a>
              <a href="#">报表导出</a>
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default App
