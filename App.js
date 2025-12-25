import React, { useEffect, useState } from "react";
import './App.css';


function App() {
  const API = "http://localhost:8080";

  const [employees, setEmployees] = useState([]);
  const [departments, setDepartments] = useState([]);

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [salary, setSalary] = useState("");
  const [deptId, setDeptId] = useState("");

  const [newDept, setNewDept] = useState("");
  const [editingId, setEditingId] = useState(null);

  const [dashboard, setDashboard] = useState(null);
  const [reportDept, setReportDept] = useState("");
  const [reportData, setReportData] = useState([]);

  const [activeTab, setActiveTab] = useState("employees"); // "employees", "dashboard", "report"

  /* ---------------- Fetch APIs ---------------- */
  const fetchEmployees = async () => {
    const res = await fetch(`${API}/employees`);
    const data = await res.json();
    setEmployees(data || []);
  };

  const fetchDepartments = async () => {
    const res = await fetch(`${API}/departments`);
    const data = await res.json();
    setDepartments(data || []);
  };

  const fetchDashboard = async () => {
    const res = await fetch(`${API}/dashboard`);
    const data = await res.json();
    setDashboard(data);
  };

  const fetchReport = async (deptId = "") => {
    const res = await fetch(`${API}/report${deptId ? "?dept_id=" + deptId : ""}`);
    const data = await res.json();
    setReportData(data || []);
  };

  useEffect(() => {
    fetchEmployees();
    fetchDepartments();
  }, []);

  /* ---------------- Department ---------------- */
  const handleAddDepartment = async (e) => {
    e.preventDefault();
    if (!newDept.trim()) return;

    await fetch(`${API}/departments`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ dept_name: newDept }),
    });

    setNewDept("");
    fetchDepartments();
  };

  /* ---------------- Employee ---------------- */
  const handleSubmit = async (e) => {
    e.preventDefault();

    const payload = {
      name,
      email,
      salary: Number(salary),
      dept_id: deptId === "" ? null : Number(deptId),
    };

    const url = editingId
      ? `${API}/employees/${editingId}`
      : `${API}/employees`;

    const method = editingId ? "PUT" : "POST";

    await fetch(url, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    resetForm();
    fetchEmployees();
  };

  const resetForm = () => {
    setName("");
    setEmail("");
    setSalary("");
    setDeptId("");
    setEditingId(null);
  };

  const handleEdit = (emp) => {
    setEditingId(emp.id);
    setName(emp.name);
    setEmail(emp.email);
    setSalary(emp.salary);
    setDeptId(emp.dept_id || "");
  };

  const handleDelete = async (id) => {
    await fetch(`${API}/employees/${id}`, { method: "DELETE" });
    fetchEmployees();
  };

  /* ---------------- Handle Tab Click ---------------- */
  const handleTabClick = (tab) => {
    setActiveTab(tab);
    if (tab === "dashboard") fetchDashboard();
    if (tab === "report") fetchReport(reportDept);
  };

  /* ---------------- UI ---------------- */
  return (
    <div style={{ padding: 30 }}>
      <h2>Employee Management System</h2>

      {/* ----------- Tabs ----------- */}
      <div style={{ marginBottom: 20 }}>
        <button onClick={() => handleTabClick("employees")}>Employees</button>
        <button onClick={() => handleTabClick("dashboard")}>Dashboard</button>
        <button onClick={() => handleTabClick("report")}>Report</button>
      </div>

      {/* ----------- Tab Contents ----------- */}
      {activeTab === "dashboard" && dashboard && (
        <div>
          <h3>Dashboard</h3>
          <div>Total Employees: {dashboard.total_employees}</div>
          <div>Total Departments: {dashboard.total_departments}</div>
        
          <div>
            Employees per Department:
            <ul>
              {Object.entries(dashboard.employees_per_dept).map(([name, count]) => (
                <li key={name}>{name}: {count}</li>
              ))}
            </ul>
          </div>
        </div>
      )}

      {activeTab === "report" && (
        <div>
          <h3>Report</h3>
          <select value={reportDept} onChange={(e) => { setReportDept(e.target.value); fetchReport(e.target.value); }}>
            <option value="">-- All Departments --</option>
            {departments.map((d) => (
              <option key={d.id} value={d.id}>{d.dept_name}</option>
            ))}
          </select>

          <table border="1" cellPadding="8" style={{ marginTop: 10 }}>
            <thead>
              <tr>
                <th>Name</th>
                <th>Email</th>
                <th>Salary</th>
                <th>Department</th>
              </tr>
            </thead>
            <tbody>
              {reportData.length === 0 ? (
                <tr><td colSpan="4">No data</td></tr>
              ) : (
                reportData.map((e) => (
                  <tr key={e.id}>
                    <td>{e.name}</td>
                    <td>{e.email}</td>
                    <td>{e.salary}</td>
                    <td>{e.dept_name || "Not Assigned"}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}

      {activeTab === "employees" && (
        <div>
          {/* ----------- Add Department ----------- */}
          <h3>Add Department</h3>
          <form onSubmit={handleAddDepartment}>
            <input
              placeholder="Department Name"
              value={newDept}
              onChange={(e) => setNewDept(e.target.value)}
              required
            />
            <button type="submit">Add Department</button>
          </form>

          <hr />

          {/* ----------- Employee Form ----------- */}
          <form onSubmit={handleSubmit}>
            <input
              placeholder="Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
            <input
              placeholder="Email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
            <input
              placeholder="Salary"
              type="number"
              value={salary}
              onChange={(e) => setSalary(e.target.value)}
              required
            />
            <select value={deptId} onChange={(e) => setDeptId(e.target.value)}>
              <option value="">-- No Department --</option>
              {departments.map((d) => (
                <option key={d.id} value={d.id}>{d.dept_name}</option>
              ))}
            </select>
            <button type="submit">{editingId ? "Update Employee" : "Add Employee"}</button>
            {editingId && <button type="button" onClick={resetForm}>Cancel</button>}
          </form>

          <hr />

          {/* ----------- Employee Table ----------- */}
          <table border="1" cellPadding="8">
            <thead>
              <tr>
                <th>Name</th>
                <th>Email</th>
                <th>Salary</th>
                <th>Department</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {employees.length === 0 ? (
                <tr><td colSpan="5">No employees found</td></tr>
              ) : (
                employees.map((e) => (
                  <tr key={e.id}>
                    <td>{e.name}</td>
                    <td>{e.email}</td>
                    <td>{e.salary}</td>
                    <td>{e.dept_name || "Not Assigned"}</td>
                    <td>
                      <button onClick={() => handleEdit(e)}>Edit</button>
                      <button onClick={() => handleDelete(e.id)}>Delete</button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

export default App;
