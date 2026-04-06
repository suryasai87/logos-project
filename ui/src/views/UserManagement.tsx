// Copyright 2024-2026 LOGOS Contributors
// SPDX-License-Identifier: Apache-2.0

import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { PageHeader, Badge, Card, Button, Input } from '../components/common';

interface User {
  id: string;
  name: string;
  email: string;
  role: 'admin' | 'editor' | 'viewer' | 'auditor';
  scope: string;
}

const roleColors: Record<string, string> = {
  admin: 'red',
  editor: 'indigo',
  viewer: 'emerald',
  auditor: 'amber',
};

const sampleUsers: User[] = [
  { id: '1', name: 'Admin User', email: 'admin@logos.dev', role: 'admin', scope: '*' },
  { id: '2', name: 'Dr. Smith', email: 'smith@hospital.org', role: 'editor', scope: 'healthcare' },
  { id: '3', name: 'Analyst', email: 'analyst@corp.com', role: 'viewer', scope: 'financial' },
  { id: '4', name: 'Compliance Officer', email: 'compliance@corp.com', role: 'auditor', scope: '*' },
];

export default function UserManagement() {
  const [users] = useState<User[]>(sampleUsers);
  const [showForm, setShowForm] = useState(false);

  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="User Management"
        subtitle="Manage roles and access permissions"
      >
        <Button onClick={() => setShowForm(!showForm)}>+ Add User</Button>
      </PageHeader>

      <AnimatePresence>
        {showForm && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
          >
            <Card className="mb-4">
              <div className="grid grid-cols-4 gap-3">
                <Input label="Name" placeholder="Full name" />
                <Input label="Email" placeholder="user@example.com" />
                <div>
                  <label className="block text-xs text-slate-400 mb-1">Role</label>
                  <select className="w-full bg-slate-900 border border-slate-700 rounded-lg px-3 py-2 text-sm text-white">
                    <option value="viewer">Viewer</option>
                    <option value="editor">Editor</option>
                    <option value="auditor">Auditor</option>
                    <option value="admin">Admin</option>
                  </select>
                </div>
                <div className="flex items-end">
                  <Button className="w-full">Add</Button>
                </div>
              </div>
            </Card>
          </motion.div>
        )}
      </AnimatePresence>

      <Card>
        <div className="divide-y divide-slate-700">
          {users.map((user, i) => (
            <motion.div
              key={user.id}
              initial={{ opacity: 0, x: -10 }}
              animate={{ opacity: 1, x: 0 }}
              transition={{ delay: i * 0.05 }}
              className="flex items-center justify-between py-3"
            >
              <div className="flex items-center gap-3">
                <div className="w-8 h-8 rounded-full bg-slate-700 flex items-center justify-center text-xs font-bold text-white">
                  {user.name[0]}
                </div>
                <div>
                  <p className="text-sm text-white font-medium">{user.name}</p>
                  <p className="text-xs text-slate-500">{user.email}</p>
                </div>
              </div>
              <div className="flex items-center gap-3">
                <Badge color={roleColors[user.role]}>{user.role}</Badge>
                <span className="text-xs text-slate-500">Scope: {user.scope}</span>
              </div>
            </motion.div>
          ))}
        </div>
      </Card>
    </div>
  );
}
