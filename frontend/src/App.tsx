import {
  ArrowLeft,
  Check,
  ChevronDown,
  CirclePlus,
  DoorOpen,
  Hash,
  LogOut,
  Menu,
  MessageSquareText,
  PanelRightClose,
  PanelRightOpen,
  Radio,
  RefreshCw,
  Search,
  Send,
  Settings2,
  Sparkles,
  UserPlus,
  Users,
  X,
} from "lucide-react";
import { FormEvent, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError } from "./api";
import type { LoginResult, Message, Room, SocketMessage, SocketState, User } from "./types";

const TOKEN_KEY = "pulse_chat_token";

function initials(name: string) {
  return name.trim().slice(0, 2).toUpperCase();
}

function avatarHue(name: string) {
  return [...name].reduce((sum, char) => sum + char.charCodeAt(0), 0) % 360;
}

function formatTime(value: string) {
  return new Intl.DateTimeFormat("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(new Date(value));
}

function friendlyError(error: unknown) {
  if (!(error instanceof Error)) return "发生了未知错误";
  const known: Record<string, string> = {
    "invalid username or password": "用户名或密码不正确",
    "username or email already exists": "用户名或邮箱已被使用",
    "invalid registration input": "请检查用户名、邮箱和密码格式",
    "invalid room input": "房间名称或描述不符合要求",
    "Failed to fetch": "无法连接服务器，请确认后端已启动",
  };
  return known[error.message] || error.message;
}

function Avatar({ name, size = "md" }: { name: string; size?: "sm" | "md" | "lg" }) {
  return (
    <span
      className={`avatar avatar-${size}`}
      style={{ "--avatar-hue": avatarHue(name) } as React.CSSProperties}
      aria-hidden="true"
    >
      {initials(name)}
    </span>
  );
}

function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <div className={`brand ${compact ? "brand-compact" : ""}`}>
      <span className="brand-mark"><Radio size={compact ? 18 : 22} /></span>
      <span>PULSE</span>
    </div>
  );
}

function AuthScreen({ onAuthenticated }: { onAuthenticated: (result: LoginResult) => void }) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError("");
    setLoading(true);
    try {
      if (mode === "register") {
        await api.register({ username, email, password });
      }
      const result = await api.login({ username, password });
      onAuthenticated(result);
    } catch (submitError) {
      setError(friendlyError(submitError));
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="auth-shell">
      <div className="auth-art" aria-hidden="true" />
      <section className="auth-panel">
        <div className="auth-panel-inner">
          <Brand />
          <div className="auth-copy">
            <p className="eyebrow"><span /> REAL-TIME NETWORK</p>
            <h1>接入此刻，<br />让对话发生。</h1>
            <p>一个干净、快速、持续在线的聊天空间。</p>
          </div>

          <div className="auth-form-wrap">
            <div className="segmented" aria-label="登录模式">
              <button className={mode === "login" ? "active" : ""} onClick={() => setMode("login")} type="button">登录</button>
              <button className={mode === "register" ? "active" : ""} onClick={() => setMode("register")} type="button">注册</button>
            </div>

            <form onSubmit={submit} className="auth-form">
              <label>
                <span>用户名</span>
                <input value={username} onChange={(event) => setUsername(event.target.value)} minLength={3} maxLength={50} autoComplete="username" placeholder="你的用户名" required />
              </label>
              {mode === "register" && (
                <label>
                  <span>邮箱</span>
                  <input type="email" value={email} onChange={(event) => setEmail(event.target.value)} maxLength={120} autoComplete="email" placeholder="name@example.com" required />
                </label>
              )}
              <label>
                <span>密码</span>
                <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} minLength={6} maxLength={72} autoComplete={mode === "login" ? "current-password" : "new-password"} placeholder="至少 6 位" required />
              </label>

              {error && <div className="form-error" role="alert">{error}</div>}
              <button className="primary-button auth-submit" disabled={loading} type="submit">
                {loading ? <RefreshCw className="spin" size={18} /> : mode === "login" ? <ArrowLeft className="enter-icon" size={18} /> : <UserPlus size={18} />}
                {loading ? "正在连接" : mode === "login" ? "进入 Pulse" : "创建并进入"}
              </button>
            </form>
          </div>
        </div>
        <div className="auth-foot"><span>Encrypted session</span><span>v1.0</span></div>
      </section>
    </main>
  );
}

function CreateRoomDialog({ onClose, onCreate }: { onClose: () => void; onCreate: (name: string, description: string) => Promise<void> }) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      await onCreate(name, description);
      onClose();
    } catch (createError) {
      setError(friendlyError(createError));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="modal-backdrop" onMouseDown={(event) => event.target === event.currentTarget && onClose()}>
      <section className="modal" role="dialog" aria-modal="true" aria-labelledby="create-room-title">
        <header>
          <div><p className="eyebrow">NEW CHANNEL</p><h2 id="create-room-title">创建房间</h2></div>
          <button className="icon-button" onClick={onClose} title="关闭"><X size={19} /></button>
        </header>
        <form onSubmit={submit}>
          <label><span>房间名称</span><input autoFocus value={name} onChange={(event) => setName(event.target.value)} maxLength={80} placeholder="例如：产品讨论" required /></label>
          <label><span>房间描述</span><textarea value={description} onChange={(event) => setDescription(event.target.value)} maxLength={255} rows={3} placeholder="这个房间聊些什么？" /></label>
          {error && <div className="form-error">{error}</div>}
          <footer>
            <button className="secondary-button" type="button" onClick={onClose}>取消</button>
            <button className="primary-button" disabled={loading} type="submit">{loading ? <RefreshCw className="spin" size={17} /> : <CirclePlus size={17} />}创建房间</button>
          </footer>
        </form>
      </section>
    </div>
  );
}

function SocketBadge({ state }: { state: SocketState }) {
  const labels: Record<SocketState, string> = { connecting: "连接中", online: "实时在线", retrying: "正在重连", offline: "未连接" };
  return <span className={`socket-badge socket-${state}`}><i />{labels[state]}</span>;
}

function ChatApp({ initialToken, initialUser, onLogout }: { initialToken: string; initialUser: User; onLogout: () => void }) {
  const [rooms, setRooms] = useState<Room[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [onlineUsers, setOnlineUsers] = useState<User[]>([]);
  const [socketState, setSocketState] = useState<SocketState>("offline");
  const [needsJoin, setNeedsJoin] = useState(false);
  const [loadingRooms, setLoadingRooms] = useState(true);
  const [loadingChat, setLoadingChat] = useState(false);
  const [loadingOlder, setLoadingOlder] = useState(false);
  const [composer, setComposer] = useState("");
  const [query, setQuery] = useState("");
  const [createOpen, setCreateOpen] = useState(false);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [membersOpen, setMembersOpen] = useState(true);
  const [toast, setToast] = useState("");
  const [roomVersion, setRoomVersion] = useState(0);
  const socketRef = useRef<WebSocket | null>(null);
  const messageEndRef = useRef<HTMLDivElement | null>(null);
  const shouldScrollRef = useRef(true);

  const selectedRoom = rooms.find((room) => room.id === selectedId) || null;
  const filteredRooms = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return normalized ? rooms.filter((room) => `${room.name} ${room.description}`.toLowerCase().includes(normalized)) : rooms;
  }, [query, rooms]);

  const loadRooms = useCallback(async () => {
    setLoadingRooms(true);
    try {
      const loaded = await api.rooms(initialToken);
      setRooms(loaded);
      setSelectedId((current) => current && loaded.some((room) => room.id === current) ? current : loaded[0]?.id ?? null);
    } catch (error) {
      setToast(friendlyError(error));
    } finally {
      setLoadingRooms(false);
    }
  }, [initialToken]);

  useEffect(() => { void loadRooms(); }, [loadRooms]);

  useEffect(() => {
    if (!selectedId) {
      setMessages([]);
      setOnlineUsers([]);
      setSocketState("offline");
      return;
    }
	const roomId = selectedId;

    let cancelled = false;
    let socket: WebSocket | null = null;
    let retryTimer: number | undefined;
    setLoadingChat(true);
    setNeedsJoin(false);
    setMessages([]);
    setOnlineUsers([]);

    const refreshOnline = async () => {
      try {
		const users = await api.onlineUsers(initialToken, roomId);
        if (!cancelled) setOnlineUsers(users);
      } catch {
        // The next socket event will retry this lightweight presence refresh.
      }
    };

    const connect = () => {
      if (cancelled) return;
      setSocketState("connecting");
      const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
		socket = new WebSocket(`${protocol}//${window.location.host}/api/v1/ws/rooms/${roomId}`, ["access_token", initialToken]);
      socketRef.current = socket;

      socket.onopen = () => {
        if (cancelled) return;
        setSocketState("online");
        void refreshOnline();
      };
      socket.onmessage = (event) => {
        if (cancelled) return;
        try {
          const payload = JSON.parse(event.data) as SocketMessage;
          if (payload.type === "chat" && payload.message) {
            shouldScrollRef.current = true;
            setMessages((current) => current.some((item) => item.id === payload.message!.id) ? current : [...current, payload.message!]);
          } else if (payload.type === "user_joined" || payload.type === "user_left") {
            setToast(`${payload.username || "一位用户"}${payload.type === "user_joined" ? "进入了房间" : "离开了房间"}`);
            void refreshOnline();
          } else if (payload.type === "error") {
            setToast(payload.error || "消息发送失败");
          }
        } catch {
          setToast("收到无法解析的实时消息");
        }
      };
      socket.onclose = () => {
        if (cancelled) return;
        setSocketState("retrying");
        retryTimer = window.setTimeout(connect, 2400);
      };
      socket.onerror = () => socket?.close();
    };

    async function initialize() {
      try {
		const history = await api.history(initialToken, roomId);
        if (cancelled) return;
        shouldScrollRef.current = true;
        setMessages(history);
        setNeedsJoin(false);
        await refreshOnline();
        connect();
      } catch (error) {
        if (cancelled) return;
        if (error instanceof ApiError && error.status === 403) {
          setNeedsJoin(true);
          setSocketState("offline");
        } else {
          setToast(friendlyError(error));
          setSocketState("offline");
        }
      } finally {
        if (!cancelled) setLoadingChat(false);
      }
    }

    void initialize();
    return () => {
      cancelled = true;
      if (retryTimer) window.clearTimeout(retryTimer);
      socket?.close();
      if (socketRef.current === socket) socketRef.current = null;
    };
  }, [initialToken, roomVersion, selectedId]);

  useEffect(() => {
    if (shouldScrollRef.current) {
      messageEndRef.current?.scrollIntoView({ behavior: messages.length > 20 ? "auto" : "smooth" });
      shouldScrollRef.current = false;
    }
  }, [messages]);

  useEffect(() => {
    if (!toast) return;
    const timer = window.setTimeout(() => setToast(""), 3000);
    return () => window.clearTimeout(timer);
  }, [toast]);

  async function createRoom(name: string, description: string) {
    const room = await api.createRoom(initialToken, { name, description });
    setRooms((current) => [room, ...current]);
    setSelectedId(room.id);
    setSidebarOpen(false);
  }

  async function joinSelectedRoom() {
    if (!selectedId) return;
    try {
      await api.joinRoom(initialToken, selectedId);
      setRoomVersion((version) => version + 1);
    } catch (error) {
      setToast(friendlyError(error));
    }
  }

  async function loadOlder() {
    if (!selectedId || !messages[0]) return;
    setLoadingOlder(true);
    try {
      const older = await api.history(initialToken, selectedId, messages[0].id);
      setMessages((current) => [...older, ...current]);
      if (older.length === 0) setToast("已经到达最早的消息");
    } catch (error) {
      setToast(friendlyError(error));
    } finally {
      setLoadingOlder(false);
    }
  }

  function sendMessage(event: FormEvent) {
    event.preventDefault();
    const content = composer.trim();
    if (!content) return;
    if (socketRef.current?.readyState !== WebSocket.OPEN) {
      setToast("实时连接尚未就绪");
      return;
    }
    socketRef.current.send(JSON.stringify({ type: "chat", content }));
    setComposer("");
  }

  return (
    <main className={`app-shell ${membersOpen ? "members-visible" : ""}`}>
      {sidebarOpen && <button className="mobile-scrim" onClick={() => setSidebarOpen(false)} aria-label="关闭房间列表" />}
      <aside className={`sidebar ${sidebarOpen ? "sidebar-open" : ""}`}>
        <header className="sidebar-brand">
          <Brand compact />
          <button className="icon-button mobile-only" onClick={() => setSidebarOpen(false)} title="关闭"><X size={19} /></button>
        </header>

        <div className="workspace-row">
          <span className="workspace-icon"><Sparkles size={18} /></span>
          <div><strong>Pulse Network</strong><small>{rooms.length} 个房间</small></div>
          <ChevronDown size={16} />
        </div>

        <div className="sidebar-tools">
          <div className="search-field"><Search size={16} /><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="搜索房间" aria-label="搜索房间" /></div>
          <button className="icon-button accent-icon" onClick={() => setCreateOpen(true)} title="创建房间"><CirclePlus size={19} /></button>
        </div>

        <div className="section-label"><span>频道</span><span>{filteredRooms.length}</span></div>
        <nav className="room-list" aria-label="房间">
          {loadingRooms ? (
            <div className="sidebar-loading"><RefreshCw className="spin" size={18} />正在同步</div>
          ) : filteredRooms.length ? filteredRooms.map((room) => (
            <button key={room.id} className={`room-item ${selectedId === room.id ? "active" : ""}`} onClick={() => { setSelectedId(room.id); setSidebarOpen(false); }}>
              <span className="room-hash"><Hash size={16} /></span>
              <span><strong>{room.name}</strong><small>{room.description || "暂无描述"}</small></span>
              {selectedId === room.id && <i />}
            </button>
          )) : (
            <div className="sidebar-empty"><MessageSquareText size={22} /><span>没有找到房间</span></div>
          )}
        </nav>

        <footer className="profile-bar">
          <Avatar name={initialUser.username} />
          <div><strong>{initialUser.username}</strong><small><i /> 在线</small></div>
          <button className="icon-button" title="设置"><Settings2 size={17} /></button>
          <button className="icon-button" onClick={onLogout} title="退出登录"><LogOut size={17} /></button>
        </footer>
      </aside>

      <section className="chat-column">
        <header className="chat-header">
          <button className="icon-button mobile-only" onClick={() => setSidebarOpen(true)} title="房间列表"><Menu size={20} /></button>
          {selectedRoom ? (
            <><span className="channel-icon"><Hash size={19} /></span><div className="channel-title"><strong>{selectedRoom.name}</strong><span>{selectedRoom.description || "实时对话频道"}</span></div><SocketBadge state={socketState} /></>
          ) : <div className="channel-title"><strong>Pulse Network</strong><span>选择一个房间开始</span></div>}
          <button className="icon-button members-toggle" onClick={() => setMembersOpen((open) => !open)} title={membersOpen ? "隐藏成员" : "显示成员"}>{membersOpen ? <PanelRightClose size={19} /> : <PanelRightOpen size={19} />}</button>
        </header>

        {!selectedRoom ? (
          <div className="empty-chat visual-empty">
            <div className="empty-symbol"><Radio size={30} /></div>
            <h2>等待第一个信号</h2>
            <p>{rooms.length ? "从左侧选择一个房间。" : "创建一个房间，开始新的对话。"}</p>
            {!rooms.length && <button className="primary-button" onClick={() => setCreateOpen(true)}><CirclePlus size={17} />创建房间</button>}
          </div>
        ) : needsJoin ? (
          <div className="empty-chat join-state">
            <div className="empty-symbol"><DoorOpen size={29} /></div>
            <p className="eyebrow">PRIVATE CHANNEL</p>
            <h2>{selectedRoom.name}</h2>
            <p>{selectedRoom.description || "加入后即可查看历史消息并参与实时讨论。"}</p>
            <button className="primary-button" onClick={joinSelectedRoom}><UserPlus size={17} />加入房间</button>
          </div>
        ) : (
          <>
            <div className="message-feed">
              {loadingChat ? (
                <div className="feed-loading"><span className="signal-loader"><i /><i /><i /></span><p>正在接入频道</p></div>
              ) : (
                <>
                  {messages.length > 0 && <button className="older-button" onClick={loadOlder} disabled={loadingOlder}>{loadingOlder ? <RefreshCw className="spin" size={14} /> : <ChevronDown className="up-icon" size={14} />}加载更早消息</button>}
                  {!messages.length && <div className="conversation-start"><span><Hash size={22} /></span><h2>{selectedRoom.name}</h2><p>这里是频道的起点。</p></div>}
                  <div className="messages-list">
                    {messages.map((message, index) => {
                      const own = message.user_id === initialUser.id;
                      const previous = messages[index - 1];
                      const grouped = previous?.user_id === message.user_id && new Date(message.created_at).getTime() - new Date(previous.created_at).getTime() < 5 * 60 * 1000;
                      return (
                        <article className={`message ${own ? "message-own" : ""} ${grouped ? "message-grouped" : ""}`} key={message.id}>
                          {!grouped && <Avatar name={message.username} />}
                          <div className="message-body">
                            {!grouped && <header><strong>{own ? "你" : message.username}</strong><time>{formatTime(message.created_at)}</time></header>}
                            <p>{message.content}</p>
                          </div>
                        </article>
                      );
                    })}
                  </div>
                  <div ref={messageEndRef} />
                </>
              )}
            </div>

            <form className="composer" onSubmit={sendMessage}>
              <textarea value={composer} onChange={(event) => setComposer(event.target.value)} onKeyDown={(event) => { if (event.key === "Enter" && !event.shiftKey) { event.preventDefault(); event.currentTarget.form?.requestSubmit(); } }} maxLength={1000} rows={1} placeholder={`发送消息到 #${selectedRoom.name}`} aria-label="消息内容" />
              <span className="composer-count">{composer.length}/1000</span>
              <button className="send-button" type="submit" disabled={!composer.trim() || socketState !== "online"} title="发送消息"><Send size={18} /></button>
            </form>
          </>
        )}
      </section>

      <aside className="members-panel">
        <header><div><p className="eyebrow">PRESENCE</p><h2>在线成员</h2></div><span>{onlineUsers.length}</span></header>
        <div className="member-list">
          {onlineUsers.length ? onlineUsers.map((member) => (
            <div className="member-row" key={member.id}><span className="presence-avatar"><Avatar name={member.username} /><i /></span><div><strong>{member.username}</strong><small>{member.id === initialUser.id ? "你 · 当前设备" : "正在频道中"}</small></div>{member.id === initialUser.id && <Check size={15} />}</div>
          )) : <div className="members-empty"><Users size={23} /><span>{selectedRoom && !needsJoin ? "等待成员上线" : "暂无在线成员"}</span></div>}
        </div>
        <footer><span className="pulse-line"><i /><i /><i /></span><span>Presence updates live</span></footer>
      </aside>

      {createOpen && <CreateRoomDialog onClose={() => setCreateOpen(false)} onCreate={createRoom} />}
      {toast && <div className="toast" role="status"><Radio size={16} />{toast}</div>}
    </main>
  );
}

export default function App() {
  const [token, setToken] = useState(() => localStorage.getItem(TOKEN_KEY) || "");
  const [user, setUser] = useState<User | null>(null);
  const [booting, setBooting] = useState(Boolean(token));

  useEffect(() => {
    if (!token) {
      setBooting(false);
      return;
    }
    let cancelled = false;
    api.me(token).then((currentUser) => {
      if (!cancelled) setUser(currentUser);
    }).catch(() => {
      if (!cancelled) {
        localStorage.removeItem(TOKEN_KEY);
        setToken("");
      }
    }).finally(() => {
      if (!cancelled) setBooting(false);
    });
    return () => { cancelled = true; };
  }, [token]);

  function authenticated(result: LoginResult) {
    localStorage.setItem(TOKEN_KEY, result.token);
    setToken(result.token);
    setUser(result.user);
  }

  function logout() {
    localStorage.removeItem(TOKEN_KEY);
    setToken("");
    setUser(null);
  }

  if (booting) {
    return <main className="boot-screen"><Brand /><span className="signal-loader"><i /><i /><i /></span></main>;
  }
  if (!token || !user) return <AuthScreen onAuthenticated={authenticated} />;
  return <ChatApp initialToken={token} initialUser={user} onLogout={logout} />;
}
