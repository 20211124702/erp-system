import request from './request'

export interface LoginParams {
  username: string
  password: string
}

export interface LoginResult {
  token: string
  user: {
    id: number
    username: string
    realName: string
    email?: string
    phone?: string
    avatar?: string
    deptId?: number
  }
}

export const login = (params: LoginParams) => {
  return request.post<LoginResult>('/public/login', params)
}

export const register = (params: {
  username: string
  password: string
  realName: string
  email?: string
  phone?: string
  employeeNo?: string
  deptId?: number
}) => {
  return request.post('/public/register', params)
}

export const getUserInfo = () => {
  return request.get('/users/me')
}

export const getUserList = (params: { page?: number; size?: number }) => {
  return request.get('/users', { params })
}
