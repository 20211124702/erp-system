import { Card, Statistic, Row, Col, Table, Tag, Avatar, Progress } from 'antd'
import { UserOutlined, TeamOutlined, UserAddOutlined, ClockCircleOutlined } from '@ant-design/icons'
import './App.css'

function App() {
  const employeeColumns = [
    {
      title: '姓名',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Avatar icon={<UserOutlined />} size="small" />
          {name}
        </div>
      ),
    },
    {
      title: '部门',
      dataIndex: 'department',
      key: 'department',
    },
    {
      title: '职位',
      dataIndex: 'position',
      key: 'position',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const color = status === '在职' ? 'green' : status === '试用期' ? 'blue' : 'orange'
        return <Tag color={color}>{status}</Tag>
      },
    },
  ]

  const employeeData = [
    { key: '1', name: '张三', department: '技术部', position: '高级工程师', status: '在职' },
    { key: '2', name: '李四', department: '销售部', position: '销售经理', status: '在职' },
    { key: '3', name: '王五', department: '财务部', position: '会计', status: '试用期' },
    { key: '4', name: '赵六', department: '人事部', position: 'HR专员', status: '在职' },
  ]

  return (
    <div className="hr-app">
      <h2>人力资源</h2>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Card>
            <Statistic
              title="员工总数"
              value={156}
              prefix={<TeamOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="本月入职"
              value={8}
              prefix={<UserAddOutlined />}
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="本月离职"
              value={3}
              prefix={<UserOutlined />}
              valueStyle={{ color: '#cf1322' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="待审批"
              value={12}
              prefix={<ClockCircleOutlined />}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={16}>
        <Col span={16}>
          <Card title="员工列表" extra={<a href="#">查看全部</a>}>
            <Table columns={employeeColumns} dataSource={employeeData} pagination={false} />
          </Card>
        </Col>
        <Col span={8}>
          <Card title="部门分布">
            <div className="dept-item">
              <span>技术部</span>
              <Progress percent={35} size="small" />
              <span>54人</span>
            </div>
            <div className="dept-item">
              <span>销售部</span>
              <Progress percent={28} size="small" />
              <span>44人</span>
            </div>
            <div className="dept-item">
              <span>财务部</span>
              <Progress percent={15} size="small" />
              <span>23人</span>
            </div>
            <div className="dept-item">
              <span>人事部</span>
              <Progress percent={12} size="small" />
              <span>19人</span>
            </div>
            <div className="dept-item">
              <span>行政部</span>
              <Progress percent={10} size="small" />
              <span>16人</span>
            </div>
          </Card>

          <Card title="待办事项" style={{ marginTop: 16 }}>
            <div className="todo-item">
              <Tag color="red">紧急</Tag>
              <span>3个入职审批待处理</span>
            </div>
            <div className="todo-item">
              <Tag color="orange">重要</Tag>
              <span>本月考勤统计</span>
            </div>
            <div className="todo-item">
              <Tag color="blue">一般</Tag>
              <span>员工培训计划制定</span>
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default App
