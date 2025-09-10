Absolutely! Let’s upgrade your frontend to use **TypeScript** with **Vite’s `react-ts` template**, and convert all `.jsx` files to `.tsx` with proper type safety.

---

# ✅ Go + React TypeScript Frontend (Vite + TS + React Query + React Router)

---

## 🧱 Step 1: Recreate Frontend with Vite + TypeScript

```bash
npm create vite@latest social-frontend -- --template react-ts
cd social-frontend
npm install
```

---

## 📦 Step 2: Install Dependencies

```bash
npm install axios react-router-dom @tanstack/react-query
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```

---

## 🎨 Step 3: Setup Tailwind CSS

✅ `tailwind.config.js`

```js
/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {},
  },
  plugins: [],
}
```

✅ Add to `src/index.css`:

```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

---

## 🌐 Step 4: API Client with TypeScript (`src/api/client.ts`)

```ts
// src/api/client.ts
import axios, { AxiosInstance } from 'axios';

const API_BASE_URL = 'http://localhost:8080';

const api: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export { api };
```

---

## ⚙️ Step 5: Setup React Query Provider (`src/main.tsx`)

```tsx
// src/main.tsx
import React from 'react';
import ReactDOM from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import App from './App';
import './index.css';

const queryClient = new QueryClient();

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </QueryClientProvider>
  </React.StrictMode>
);
```

> ✅ Note: `!` after `getElementById('root')` tells TypeScript it’s non-null.

---

## 📄 Step 6: Define TypeScript Interfaces (`src/types/index.ts`)

```ts
// src/types/index.ts

export interface User {
  user_id: number;
  username: string;
  email: string;
  full_name: string;
  bio: string;
  profile_picture_url: string | null;
  is_verified: boolean;
  created_at: string;
  updated_at: string;
  last_seen: string | null;
  status: 'online' | 'offline' | 'away';
}

export interface CreateUserRequest {
  username: string;
  email: string;
  password: string;
  full_name?: string;
  bio?: string;
  profile_picture_url?: string;
}

export interface Post {
  post_id: number;
  user_id: number;
  content: string;
  media_url: string | null;
  likes_count: number;
  comments_count: number;
  is_public: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreatePostRequest {
  user_id: number;
  content: string;
  media_url?: string;
  is_public?: boolean;
}

export interface Message {
  message_id: number;
  conversation_id: number;
  sender_id: number;
  content: string;
  media_url: string | null;
  is_read: boolean;
  delivered_at: string | null;
  read_at: string | null;
  created_at: string;
}

export interface SendMessageRequest {
  sender_id: number;
  recipient_id: number;
  content: string;
  media_url?: string;
}
```

---

## 🧩 Step 7: Type-Safe Query Hooks (`src/api/hooks.ts`)

```ts
// src/api/hooks.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from './client';
import {
  User,
  CreateUserRequest,
  Post,
  CreatePostRequest,
  Message,
  SendMessageRequest,
} from '../types';

// ============ USERS ============
export const useCreateUser = () => {
  const queryClient = useQueryClient();

  return useMutation<User, Error, CreateUserRequest>({
    mutationFn: (userData) => api.post('/users', userData).then(res => res.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] });
    },
  });
};

export const useGetUser = (userId: string | undefined) => {
  return useQuery<User, Error>({
    queryKey: ['user', userId],
    queryFn: () => api.get(`/users/${userId}`).then(res => res.data),
    enabled: !!userId,
  });
};

// ============ POSTS ============
export const useCreatePost = () => {
  const queryClient = useQueryClient();

  return useMutation<Post, Error, CreatePostRequest>({
    mutationFn: (postData) => api.post('/posts', postData).then(res => res.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['posts'] });
    },
  });
};

export const useGetPostsByUser = (userId: string | undefined) => {
  return useQuery<Post[], Error>({
    queryKey: ['posts', 'user', userId],
    queryFn: () => api.get(`/posts/user/${userId}`).then(res => res.data),
    enabled: !!userId,
  });
};

// ============ MESSAGES ============
export const useSendMessage = () => {
  const queryClient = useQueryClient();

  return useMutation<Message, Error, SendMessageRequest>({
    mutationFn: (messageData) => api.post('/messages', messageData).then(res => res.data),
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ['messages', data.conversation_id] });
    },
  });
};

export const useGetMessages = (conversationId: string | undefined) => {
  return useQuery<Message[], Error>({
    queryKey: ['messages', conversationId],
    queryFn: () => api.get(`/messages/conversation/${conversationId}`).then(res => res.data),
    enabled: !!conversationId,
  });
};
```

---

## 🧭 Step 8: App with Typed Routes (`src/App.tsx`)

```tsx
// src/App.tsx
import React from 'react';
import { Routes, Route } from 'react-router-dom';
import HomePage from './pages/HomePage';
import UserPage from './pages/UserPage';
import CreatePostPage from './pages/CreatePostPage';
import MessagesPage from './pages/MessagesPage';
import SendMessagePage from './pages/SendMessagePage';
import RegisterPage from './pages/RegisterPage';

const App: React.FC = () => {
  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-blue-600 p-4 text-white shadow">
        <div className="container mx-auto flex gap-6">
          <a href="/" className="hover:underline">Home</a>
          <a href="/register" className="hover:underline">Register</a>
          <a href="/posts/new" className="hover:underline">New Post</a>
          <a href="/messages" className="hover:underline">Messages</a>
        </div>
      </nav>

      <div className="container mx-auto py-8 px-4">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/users/:id" element={<UserPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/posts/new" element={<CreatePostPage />} />
          <Route path="/messages" element={<MessagesPage />} />
          <Route path="/messages/new" element={<SendMessagePage />} />
        </Routes>
      </div>
    </div>
  );
};

export default App;
```

---

## 🖼️ Step 9: Convert All Pages to `.tsx` with Types

---

### 📄 `src/pages/RegisterPage.tsx`

```tsx
// src/pages/RegisterPage.tsx
import React, { useState } from 'react';
import { useCreateUser } from '../api/hooks';
import { CreateUserRequest } from '../types';

const RegisterPage: React.FC = () => {
  const [formData, setFormData] = useState<CreateUserRequest>({
    username: '',
    email: '',
    password: '',
    full_name: '',
    bio: '',
  });

  const { mutate, isPending, isError, error } = useCreateUser();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    mutate(formData);
  };

  return (
    <div className="max-w-md mx-auto bg-white p-6 rounded shadow">
      <h1 className="text-2xl font-bold mb-4">Register</h1>
      {isError && <div className="text-red-500 mb-4">Error: {error?.message}</div>}
      <form onSubmit={handleSubmit}>
        <div className="mb-4">
          <label className="block mb-1">Username</label>
          <input
            type="text"
            className="w-full p-2 border rounded"
            value={formData.username}
            onChange={(e) => setFormData({ ...formData, username: e.target.value })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Email</label>
          <input
            type="email"
            className="w-full p-2 border rounded"
            value={formData.email}
            onChange={(e) => setFormData({ ...formData, email: e.target.value })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Password</label>
          <input
            type="password"
            className="w-full p-2 border rounded"
            value={formData.password}
            onChange={(e) => setFormData({ ...formData, password: e.target.value })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Full Name</label>
          <input
            type="text"
            className="w-full p-2 border rounded"
            value={formData.full_name}
            onChange={(e) => setFormData({ ...formData, full_name: e.target.value })}
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Bio</label>
          <textarea
            className="w-full p-2 border rounded"
            value={formData.bio}
            onChange={(e) => setFormData({ ...formData, bio: e.target.value })}
          />
        </div>
        <button
          type="submit"
          className="w-full bg-blue-600 text-white py-2 rounded hover:bg-blue-700 disabled:opacity-50"
          disabled={isPending}
        >
          {isPending ? 'Creating...' : 'Register'}
        </button>
      </form>
    </div>
  );
};

export default RegisterPage;
```

---

### 📄 `src/pages/CreatePostPage.tsx`

```tsx
// src/pages/CreatePostPage.tsx
import React, { useState } from 'react';
import { useCreatePost } from '../api/hooks';
import { CreatePostRequest } from '../types';

const CreatePostPage: React.FC = () => {
  const [formData, setFormData] = useState<CreatePostRequest>({
    user_id: 0,
    content: '',
    media_url: '',
    is_public: true,
  });

  const { mutate, isPending, isError, error } = useCreatePost();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    mutate(formData);
  };

  return (
    <div className="max-w-md mx-auto bg-white p-6 rounded shadow">
      <h1 className="text-2xl font-bold mb-4">Create Post</h1>
      {isError && <div className="text-red-500 mb-4">Error: {error?.message}</div>}
      <form onSubmit={handleSubmit}>
        <div className="mb-4">
          <label className="block mb-1">User ID</label>
          <input
            type="number"
            className="w-full p-2 border rounded"
            value={formData.user_id || ''}
            onChange={(e) => setFormData({ ...formData, user_id: parseInt(e.target.value) })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Content</label>
          <textarea
            className="w-full p-2 border rounded"
            value={formData.content}
            onChange={(e) => setFormData({ ...formData, content: e.target.value })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Media URL (optional)</label>
          <input
            type="url"
            className="w-full p-2 border rounded"
            value={formData.media_url}
            onChange={(e) => setFormData({ ...formData, media_url: e.target.value })}
          />
        </div>
        <div className="mb-4">
          <label className="flex items-center">
            <input
              type="checkbox"
              checked={formData.is_public}
              onChange={(e) => setFormData({ ...formData, is_public: e.target.checked })}
              className="mr-2"
            />
            Public Post
          </label>
        </div>
        <button
          type="submit"
          className="w-full bg-green-600 text-white py-2 rounded hover:bg-green-700 disabled:opacity-50"
          disabled={isPending}
        >
          {isPending ? 'Posting...' : 'Create Post'}
        </button>
      </form>
    </div>
  );
};

export default CreatePostPage;
```

---

### 📄 `src/pages/SendMessagePage.tsx`

```tsx
// src/pages/SendMessagePage.tsx
import React, { useState } from 'react';
import { useSendMessage } from '../api/hooks';
import { SendMessageRequest } from '../types';

const SendMessagePage: React.FC = () => {
  const [formData, setFormData] = useState<SendMessageRequest>({
    sender_id: 0,
    recipient_id: 0,
    content: '',
    media_url: '',
  });

  const { mutate, isPending, isError, error } = useSendMessage();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    mutate(formData);
  };

  return (
    <div className="max-w-md mx-auto bg-white p-6 rounded shadow">
      <h1 className="text-2xl font-bold mb-4">Send Message</h1>
      {isError && <div className="text-red-500 mb-4">Error: {error?.message}</div>}
      <form onSubmit={handleSubmit}>
        <div className="mb-4">
          <label className="block mb-1">Sender ID</label>
          <input
            type="number"
            className="w-full p-2 border rounded"
            value={formData.sender_id || ''}
            onChange={(e) => setFormData({ ...formData, sender_id: parseInt(e.target.value) })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Recipient ID</label>
          <input
            type="number"
            className="w-full p-2 border rounded"
            value={formData.recipient_id || ''}
            onChange={(e) => setFormData({ ...formData, recipient_id: parseInt(e.target.value) })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Message</label>
          <textarea
            className="w-full p-2 border rounded"
            value={formData.content}
            onChange={(e) => setFormData({ ...formData, content: e.target.value })}
            required
          />
        </div>
        <div className="mb-4">
          <label className="block mb-1">Media URL (optional)</label>
          <input
            type="url"
            className="w-full p-2 border rounded"
            value={formData.media_url}
            onChange={(e) => setFormData({ ...formData, media_url: e.target.value })}
          />
        </div>
        <button
          type="submit"
          className="w-full bg-purple-600 text-white py-2 rounded hover:bg-purple-700 disabled:opacity-50"
          disabled={isPending}
        >
          {isPending ? 'Sending...' : 'Send Message'}
        </button>
      </form>
    </div>
  );
};

export default SendMessagePage;
```

---

### 📄 `src/pages/UserPage.tsx`

```tsx
// src/pages/UserPage.tsx
import React from 'react';
import { useParams } from 'react-router-dom';
import { useGetUser, useGetPostsByUser } from '../api/hooks';
import { User, Post } from '../types';

const UserPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const { data: user, isLoading: userLoading, error: userError } = useGetUser(id);
  const { data: posts, isLoading: postsLoading } = useGetPostsByUser(id);

  if (userLoading || postsLoading) return <div className="p-6">Loading...</div>;
  if (userError) return <div className="p-6 text-red-500">Error: {userError.message}</div>;
  if (!user) return <div className="p-6">User not found</div>;

  return (
    <div className="max-w-2xl mx-auto">
      <div className="bg-white p-6 rounded shadow mb-6">
        <h1 className="text-3xl font-bold">{user.full_name || user.username}</h1>
        <p className="text-gray-600">@{user.username}</p>
        <p className="mt-2">{user.bio}</p>
        <p className="text-sm text-gray-500">Member since {new Date(user.created_at).toLocaleDateString()}</p>
      </div>

      <h2 className="text-2xl font-bold mb-4">Posts</h2>
      <div className="space-y-4">
        {posts && posts.map((post: Post) => (
          <div key={post.post_id} className="bg-white p-4 rounded shadow">
            <p>{post.content}</p>
            {post.media_url && (
              <img src={post.media_url} alt="Post media" className="mt-2 max-h-64 rounded" />
            )}
            <div className="mt-2 text-sm text-gray-500">
              {post.likes_count} likes · {post.comments_count} comments
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default UserPage;
```

---

### 📄 `src/pages/MessagesPage.tsx`

```tsx
// src/pages/MessagesPage.tsx
import React, { useState } from 'react';
import { useGetMessages } from '../api/hooks';
import { Message } from '../types';

const MessagesPage: React.FC = () => {
  const [conversationId, setConversationId] = useState<string>('');
  const { data: messages, isLoading, error } = useGetMessages(conversationId);

  return (
    <div className="max-w-2xl mx-auto">
      <div className="mb-6">
        <input
          type="number"
          placeholder="Enter Conversation ID"
          value={conversationId}
          onChange={(e) => setConversationId(e.target.value)}
          className="p-2 border rounded w-full mb-4"
        />
        <a
          href="/messages/new"
          className="inline-block bg-blue-600 text-white py-2 px-4 rounded hover:bg-blue-700"
        >
          Send New Message
        </a>
      </div>

      {isLoading && <div>Loading messages...</div>}
      {error && <div className="text-red-500">Error: {error.message}</div>}

      {messages && messages.length > 0 && (
        <div className="space-y-4">
          {messages.map((msg: Message) => (
            <div key={msg.message_id} className={`p-4 rounded-lg ${
              msg.is_read ? 'bg-gray-100' : 'bg-blue-50'
            }`}>
              <div className="font-medium">From User #{msg.sender_id}</div>
              <div>{msg.content}</div>
              {msg.media_url && (
                <img src={msg.media_url} alt="Media" className="mt-2 max-h-48 rounded" />
              )}
              <div className="text-xs text-gray-500 mt-1">
                {new Date(msg.created_at).toLocaleString()}
                {msg.is_read && ' ✓ Read'}
              </div>
            </div>
          ))}
        </div>
      )}

      {conversationId && messages && messages.length === 0 && (
        <div>No messages in this conversation yet.</div>
      )}
    </div>
  );
};

export default MessagesPage;
```

---

### 📄 `src/pages/HomePage.tsx`

```tsx
// src/pages/HomePage.tsx
import React from 'react';

const HomePage: React.FC = () => {
  return (
    <div className="text-center py-12">
      <h1 className="text-4xl font-bold mb-4">Social Media App</h1>
      <p className="text-xl text-gray-600 mb-8">Built with Go, React TS, React Query & SQLite</p>
      <div className="space-x-4">
        <a
          href="/register"
          className="bg-blue-600 text-white py-2 px-6 rounded hover:bg-blue-700 inline-block"
        >
          Register
        </a>
        <a
          href="/posts/new"
          className="bg-green-600 text-white py-2 px-6 rounded hover:bg-green-700 inline-block"
        >
          Create Post
        </a>
        <a
          href="/messages/new"
          className="bg-purple-600 text-white py-2 px-6 rounded hover:bg-purple-700 inline-block"
        >
          Send Message
        </a>
      </div>
    </div>
  );
};

export default HomePage;
```

---

## ▶️ Step 10: Run It!

```bash
# Backend
cd ../social-api
go run main.go

# Frontend
cd ../social-frontend
npm run dev
```

Visit → http://localhost:5173

---

## ✅ Benefits of TypeScript Here

- 🧠 Auto-completion & inline docs for API responses
- 🔍 Compile-time error catching (e.g., wrong field names)
- 🧩 Reusable, shareable types across components & hooks
- 🛡️ Safer refactoring

---

## 🧹 Final Project Structure

```
social-frontend/
├── src/
│   ├── api/
│   │   ├── client.ts
│   │   └── hooks.ts
│   ├── types/
│   │   └── index.ts
│   ├── pages/
│   │   ├── HomePage.tsx
│   │   ├── RegisterPage.tsx
│   │   ├── CreatePostPage.tsx
│   │   ├── UserPage.tsx
│   │   ├── MessagesPage.tsx
│   │   └── SendMessagePage.tsx
│   ├── App.tsx
│   └── main.tsx
├── tailwind.config.js
├── tsconfig.json
└── package.json
```

---

## 🎉 Done!

You now have a **fully typed, modern React + TypeScript frontend** that talks to your Go backend with:

✅ React Query for data synchronization  
✅ React Router for navigation  
✅ Axios for HTTP  
✅ Tailwind for styling  
✅ End-to-end TypeScript safety

---

Let me know if you want to add:

- 🔐 JWT Authentication with protected routes
- 💬 Real-time chat using WebSockets
- 🖼️ Image upload with preview
- 📱 Responsive mobile layout
- 🎉 Toast notifications

Happy coding! 🚀