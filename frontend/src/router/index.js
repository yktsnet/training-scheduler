import { createRouter, createWebHistory } from 'vue-router'
import MenuView from '../views/MenuView.vue'
import PlanView from '../views/PlanView.vue'
import ReportView from '../views/ReportView.vue'
import OverviewView from '../views/OverviewView.vue'
import AdminLoginView from '../views/AdminLoginView.vue'
import AdminMenuView from '../views/AdminMenuView.vue'
import axios from 'axios'

const routes = [
  { path: '/', component: MenuView },
  { path: '/plan', component: PlanView }, 
  { path: '/report', component: ReportView }, 
  { path: '/overview', component: OverviewView },
  { path: '/admin/login', component: AdminLoginView },
  { path: '/admin/menus', component: AdminMenuView },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
})

// Navigation guard: restricts transitions while no roadmap has been generated
router.beforeEach(async (to, from, next) => {
  // Admin routes do not go through the guard
  if (to.path.startsWith('/admin')) {
    return next()
  }

  const activeAnimalId = localStorage.getItem('active_animal_id')
  if (!activeAnimalId) {
    return next()
  }

  // When trying to access a tab other than "1. Select Menu"
  if (to.path !== '/') {
    try {
      // Check with the backend whether there are plans
      const res = await axios.get('/api/plans', {
        headers: { 'X-User-Id': activeAnimalId }
      })
      const hasRoadmap = res.data && res.data.length > 0
      
      if (!hasRoadmap) {
        return next('/')
      }
    } catch (e) {
      console.error("Navigation guard error:", e)
    }
  }
  next()
})

