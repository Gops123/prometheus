import { useState, useRef, useEffect } from 'react';
import {
  Container,
  Paper,
  TextInput,
  Button,
  Stack,
  Group,
  Text,
  Box,
  ActionIcon,
  Code,
  CopyButton,
  Tooltip,
  Badge,
  ScrollArea,
  Loader,
} from '@mantine/core';
import { IconSend, IconTrash, IconCopy, IconCheck, IconPlayerPlay } from '@tabler/icons-react';
import { useNavigate } from 'react-router-dom';
import classes from './ChatPage.module.css';

interface Message {
  role: 'user' | 'assistant';
  content: string;
}

interface ChatResponse {
  conversation_id: string;
  response: {
    content: string;
    promql_query?: string;
    explanation?: string;
    suggestions?: string[];
    tokens_used?: number;
    provider: string;
    timestamp: string;
  };
  history?: Message[];
}

export default function ChatPage() {
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const [conversationId, setConversationId] = useState<string>('');
  const [isLoading, setIsLoading] = useState(false);
  const scrollRef = useRef<HTMLDivElement>(null);
  const navigate = useNavigate();

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [messages]);

  const handleSendMessage = async () => {
    if (!input.trim() || isLoading) return;

    const userMessage = input.trim();
    setInput('');

    // Add user message immediately
    setMessages((prev) => [...prev, { role: 'user', content: userMessage }]);
    setIsLoading(true);

    try {
      const response = await fetch('/api/v1/chat', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          conversation_id: conversationId || undefined,
          message: userMessage,
        }),
      });

      if (!response.ok) {
        throw new Error(`Failed to send message: ${response.statusText}`);
      }

      const data: { data: ChatResponse } = await response.json();
      
      // Update conversation ID
      if (data.data.conversation_id && !conversationId) {
        setConversationId(data.data.conversation_id);
      }

      // Add assistant response
      setMessages((prev) => [
        ...prev,
        { role: 'assistant', content: data.data.response.content },
      ]);
    } catch (error) {
      console.error('Chat error:', error);
      setMessages((prev) => [
        ...prev,
        {
          role: 'assistant',
          content: `Error: ${error instanceof Error ? error.message : 'Failed to get response'}`,
        },
      ]);
    } finally {
      setIsLoading(false);
    }
  };

  const handleClearChat = async () => {
    if (conversationId) {
      try {
        await fetch(`/api/v1/chat/history?conversation_id=${conversationId}`, {
          method: 'DELETE',
        });
      } catch (error) {
        console.error('Failed to clear conversation:', error);
      }
    }
    setMessages([]);
    setConversationId('');
  };

  const handleExecuteQuery = (query: string) => {
    // Navigate to query page with the query pre-filled
    navigate(`/query?g0.expr=${encodeURIComponent(query)}`);
  };

  const extractPromQLQuery = (content: string): string | null => {
    // Try to extract PromQL from code blocks
    const codeBlockMatch = content.match(/```(?:promql)?\s*\n([\s\S]+?)\n```/);
    if (codeBlockMatch) {
      return codeBlockMatch[1].trim();
    }
    return null;
  };

  const renderMessage = (message: Message, index: number) => {
    const isUser = message.role === 'user';
    const promqlQuery = !isUser ? extractPromQLQuery(message.content) : null;

    return (
      <Box key={index} className={classes.messageContainer}>
        <Paper
          p="md"
          radius="md"
          className={isUser ? classes.userMessage : classes.assistantMessage}
        >
          <Group justify="space-between" mb="xs">
            <Badge size="sm" variant={isUser ? 'filled' : 'light'}>
              {isUser ? 'You' : 'AI Assistant'}
            </Badge>
          </Group>
          
          <Text size="sm" style={{ whiteSpace: 'pre-wrap' }}>
            {message.content}
          </Text>

          {promqlQuery && (
            <Box mt="md">
              <Group justify="space-between" mb="xs">
                <Text size="xs" fw={600} c="dimmed">
                  PromQL Query:
                </Text>
                <Group gap="xs">
                  <CopyButton value={promqlQuery}>
                    {({ copied, copy }) => (
                      <Tooltip label={copied ? 'Copied!' : 'Copy query'}>
                        <ActionIcon
                          size="sm"
                          variant="subtle"
                          onClick={copy}
                          color={copied ? 'teal' : 'gray'}
                        >
                          {copied ? <IconCheck size={16} /> : <IconCopy size={16} />}
                        </ActionIcon>
                      </Tooltip>
                    )}
                  </CopyButton>
                  <Tooltip label="Execute query">
                    <ActionIcon
                      size="sm"
                      variant="subtle"
                      onClick={() => handleExecuteQuery(promqlQuery)}
                      color="blue"
                    >
                      <IconPlayerPlay size={16} />
                    </ActionIcon>
                  </Tooltip>
                </Group>
              </Group>
              <Code block>{promqlQuery}</Code>
            </Box>
          )}
        </Paper>
      </Box>
    );
  };

  return (
    <Container size="lg" py="xl">
      <Stack gap="md" style={{ height: 'calc(100vh - 200px)' }}>
        <Group justify="space-between">
          <div>
            <Text size="xl" fw={700}>
              AI Assistant
            </Text>
            <Text size="sm" c="dimmed">
              Ask questions about PromQL, metrics, or get help with queries
            </Text>
          </div>
          <Button
            leftSection={<IconTrash size={16} />}
            variant="subtle"
            onClick={handleClearChat}
            disabled={messages.length === 0}
          >
            Clear Chat
          </Button>
        </Group>

        <Paper
          p="md"
          radius="md"
          withBorder
          style={{ flex: 1, display: 'flex', flexDirection: 'column' }}
        >
          <ScrollArea
            style={{ flex: 1 }}
            viewportRef={scrollRef}
            type="auto"
          >
            <Stack gap="md" p="md">
              {messages.length === 0 ? (
                <Box ta="center" py="xl">
                  <Text size="lg" c="dimmed" mb="md">
                    👋 Hi! I'm your Prometheus AI assistant
                  </Text>
                  <Text size="sm" c="dimmed">
                    Try asking me things like:
                  </Text>
                  <Stack gap="xs" mt="md" align="center">
                    <Text size="sm" c="dimmed">
                      • "Show me CPU usage for all nodes"
                    </Text>
                    <Text size="sm" c="dimmed">
                      • "Explain this query: rate(http_requests_total[5m])"
                    </Text>
                    <Text size="sm" c="dimmed">
                      • "Create an alert for high disk usage"
                    </Text>
                  </Stack>
                </Box>
              ) : (
                messages.map((message, index) => renderMessage(message, index))
              )}
              {isLoading && (
                <Box className={classes.messageContainer}>
                  <Paper p="md" radius="md" className={classes.assistantMessage}>
                    <Group>
                      <Loader size="sm" />
                      <Text size="sm" c="dimmed">
                        Thinking...
                      </Text>
                    </Group>
                  </Paper>
                </Box>
              )}
            </Stack>
          </ScrollArea>

          <Group mt="md" gap="xs">
            <TextInput
              style={{ flex: 1 }}
              placeholder="Ask me anything about Prometheus..."
              value={input}
              onChange={(e) => setInput(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && !e.shiftKey) {
                  e.preventDefault();
                  handleSendMessage();
                }
              }}
              disabled={isLoading}
            />
            <Button
              onClick={handleSendMessage}
              disabled={!input.trim() || isLoading}
              leftSection={<IconSend size={16} />}
            >
              Send
            </Button>
          </Group>
        </Paper>
      </Stack>
    </Container>
  );
}
