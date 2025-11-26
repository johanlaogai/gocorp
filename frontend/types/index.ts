// 产品
export interface Product {
  id: number
  name: string
  slug: string
  sku: string
  short_desc: string
  description: string
  specifications: string
  images: string[]
  cover_image: string
  category_id: number
  status: string
  is_featured: boolean
  sort: number
  view_count: number
  meta_title: string
  meta_description: string
  meta_keywords: string
  category?: Category
  tags?: Tag[]
  created_at: string
  updated_at: string
}

// 文章
export interface Article {
  id: number
  title: string
  slug: string
  excerpt: string
  content: string
  cover_image: string
  category_id: number
  author_id: number
  status: string
  is_featured: boolean
  view_count: number
  published_at: string
  meta_title: string
  meta_description: string
  meta_keywords: string
  category?: Category
  author?: User
  tags?: Tag[]
  created_at: string
}

// 分类
export interface Category {
  id: number
  name: string
  slug: string
  description: string
  image: string
  parent_id: number | null
  sort: number
  type: 'product' | 'article'
  children?: Category[]
}

// 标签
export interface Tag {
  id: number
  name: string
  slug: string
}

// 用户
export interface User {
  id: number
  username: string
  email: string
  name: string
  avatar: string
  role: string
}

// 页面
export interface Page {
  id: number
  title: string
  slug: string
  content: string
  template: string
  status: string
  meta_title: string
  meta_description: string
  meta_keywords: string
}

// FAQ
export interface FAQ {
  id: number
  question: string
  answer: string
  category_id: number | null
  sort: number
  is_active: boolean
  category?: Category
}

// 评价
export interface Review {
  id: number
  name: string
  company: string
  position: string
  avatar: string
  content: string
  rating: number
  product_id: number | null
  is_approved: boolean
  is_featured: boolean
  product?: Product
  created_at: string
}

// 咨询
export interface Inquiry {
  id: number
  name: string
  email: string
  phone: string
  company: string
  subject: string
  message: string
  product_id: number | null
  source: string
  status: string
  created_at: string
}

// Banner
export interface Banner {
  id: number
  title: string
  subtitle: string
  image: string
  mobile_image: string
  link: string
  position: string
  sort: number
  is_active: boolean
}

// 分页数据
export interface PageData<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

// 设置
export interface Settings {
  [key: string]: string
}
