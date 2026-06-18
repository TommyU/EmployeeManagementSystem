import { Routes, Route, Navigate } from 'react-router-dom'
import AppLayout from './views/AppLayout.jsx'
import LoginPage from './views/pages/LoginPage.jsx'
import { RequireAuth } from './routes/RequireAuth.jsx'
import DashboardPage from './views/pages/DashboardPage.jsx'
import EmployeesPage from './views/pages/EmployeesPage.jsx'
import LeavePage from './views/pages/LeavePage.jsx'
import PayrollPage from './views/pages/PayrollPage.jsx'
import AssetsPage from './views/pages/AssetsPage.jsx'
import MyProfilePage from './views/pages/MyProfilePage.jsx'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />

      <Route
        element={
          <RequireAuth>
            <AppLayout />
          </RequireAuth>
        }
      >
        <Route path="/" element={<DashboardPage />} />
        <Route path="/leave" element={<LeavePage />} />
        <Route path="/payroll" element={<PayrollPage />} />
        <Route path="/me" element={<MyProfilePage />} />
        <Route
          path="/employees"
          element={
            <RequireAuth requireAdmin>
              <EmployeesPage />
            </RequireAuth>
          }
        />
        <Route
          path="/assets"
          element={
            <RequireAuth requireAdmin>
              <AssetsPage />
            </RequireAuth>
          }
        />
      </Route>

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
