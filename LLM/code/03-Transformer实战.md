---
tags: [LLM, 代码实战, Transformer, Self-Attention, GPT, PyTorch]
aliases:
  - Transformer 实战
  - Mini GPT
  - 从零构建 Transformer
phase: 3
---

# 03 - Transformer 实战

> 对应笔记：[[../3.Transformer/01-注意力机制详解]] ~ [[../3.Transformer/06-Scaling-Laws]]

---

## 实战 1：从零实现 Multi-Head Attention

```python
import torch
import torch.nn as nn
import torch.nn.functional as F
import math

class MultiHeadAttention(nn.Module):
    """完整的 Multi-Head Attention 实现"""
    
    def __init__(self, d_model, num_heads, dropout=0.1):
        super().__init__()
        assert d_model % num_heads == 0
        
        self.d_model = d_model
        self.num_heads = num_heads
        self.d_k = d_model // num_heads
        
        self.W_q = nn.Linear(d_model, d_model)
        self.W_k = nn.Linear(d_model, d_model)
        self.W_v = nn.Linear(d_model, d_model)
        self.W_o = nn.Linear(d_model, d_model)
        self.dropout = nn.Dropout(dropout)
    
    def scaled_dot_product_attention(self, Q, K, V, mask=None):
        """
        Q, K, V: (batch, heads, seq_len, d_k)
        mask:    (batch, 1, 1, seq_len) 或 (1, 1, seq_len, seq_len)
        """
        scores = torch.matmul(Q, K.transpose(-2, -1)) / math.sqrt(self.d_k)
        
        if mask is not None:
            scores = scores.masked_fill(mask == 0, float('-inf'))
        
        attn_weights = F.softmax(scores, dim=-1)
        attn_weights = self.dropout(attn_weights)
        output = torch.matmul(attn_weights, V)
        return output, attn_weights
    
    def forward(self, Q, K, V, mask=None):
        B = Q.size(0)
        
        # 投影 + 分头: (B, T, d_model) → (B, h, T, d_k)
        q = self.W_q(Q).view(B, -1, self.num_heads, self.d_k).transpose(1, 2)
        k = self.W_k(K).view(B, -1, self.num_heads, self.d_k).transpose(1, 2)
        v = self.W_v(V).view(B, -1, self.num_heads, self.d_k).transpose(1, 2)
        
        # 注意力计算
        out, attn_weights = self.scaled_dot_product_attention(q, k, v, mask)
        
        # 合并多头: (B, h, T, d_k) → (B, T, d_model)
        out = out.transpose(1, 2).contiguous().view(B, -1, self.d_model)
        return self.W_o(out), attn_weights

# ===== 测试 =====
mha = MultiHeadAttention(d_model=64, num_heads=4)
x = torch.randn(2, 10, 64)  # batch=2, seq_len=10, d=64

# Self-Attention
out, weights = mha(x, x, x)
print(f"输出形状: {out.shape}")          # [2, 10, 64]
print(f"注意力权重形状: {weights.shape}") # [2, 4, 10, 10]
print(f"权重行和 (应为1): {weights[0, 0, 0].sum().item():.4f}")

# 因果掩码
T = 10
causal_mask = torch.tril(torch.ones(T, T)).unsqueeze(0).unsqueeze(0)
out_causal, weights_causal = mha(x, x, x, mask=causal_mask)
print(f"\n因果注意力 - 位置0只看自己: {weights_causal[0, 0, 0, :3]}")  # 只有 [0] 非零
print(f"因果注意力 - 位置2看0,1,2:  {weights_causal[0, 0, 2, :5]}")  # [0,1,2] 非零
```

---

## 实战 2：从零构建 Mini GPT

```python
import torch
import torch.nn as nn
import torch.nn.functional as F
import math

# ===== 配置 =====
class GPTConfig:
    vocab_size = 256       # 字符级 tokenizer
    block_size = 128       # 最大序列长度
    n_layer = 4
    n_head = 4
    n_embd = 128
    dropout = 0.1

# ===== Transformer Block =====
class Block(nn.Module):
    def __init__(self, config):
        super().__init__()
        self.ln1 = nn.LayerNorm(config.n_embd)
        self.ln2 = nn.LayerNorm(config.n_embd)
        self.attn = CausalSelfAttention(config)
        self.mlp = nn.Sequential(
            nn.Linear(config.n_embd, 4 * config.n_embd),
            nn.GELU(),
            nn.Linear(4 * config.n_embd, config.n_embd),
            nn.Dropout(config.dropout),
        )
    
    def forward(self, x):
        x = x + self.attn(self.ln1(x))   # Pre-Norm + 残差
        x = x + self.mlp(self.ln2(x))
        return x

class CausalSelfAttention(nn.Module):
    def __init__(self, config):
        super().__init__()
        self.n_head = config.n_head
        self.d_k = config.n_embd // config.n_head
        
        self.qkv = nn.Linear(config.n_embd, 3 * config.n_embd)
        self.proj = nn.Linear(config.n_embd, config.n_embd)
        self.dropout = nn.Dropout(config.dropout)
        
        # 因果掩码 (下三角)
        self.register_buffer("mask",
            torch.tril(torch.ones(config.block_size, config.block_size))
            .view(1, 1, config.block_size, config.block_size)
        )
    
    def forward(self, x):
        B, T, C = x.shape
        
        # 一次投影得到 Q, K, V
        q, k, v = self.qkv(x).split(C, dim=2)
        q = q.view(B, T, self.n_head, self.d_k).transpose(1, 2)
        k = k.view(B, T, self.n_head, self.d_k).transpose(1, 2)
        v = v.view(B, T, self.n_head, self.d_k).transpose(1, 2)
        
        # Scaled Dot-Product + Causal Mask
        scores = (q @ k.transpose(-2, -1)) / math.sqrt(self.d_k)
        scores = scores.masked_fill(self.mask[:, :, :T, :T] == 0, float('-inf'))
        attn = self.dropout(F.softmax(scores, dim=-1))
        
        out = (attn @ v).transpose(1, 2).contiguous().view(B, T, C)
        return self.proj(out)

# ===== Mini GPT =====
class MiniGPT(nn.Module):
    def __init__(self, config):
        super().__init__()
        self.config = config
        self.tok_emb = nn.Embedding(config.vocab_size, config.n_embd)
        self.pos_emb = nn.Embedding(config.block_size, config.n_embd)
        self.blocks = nn.Sequential(*[Block(config) for _ in range(config.n_layer)])
        self.ln_f = nn.LayerNorm(config.n_embd)
        self.head = nn.Linear(config.n_embd, config.vocab_size, bias=False)
        
        # 权重共享：embedding 和输出头
        self.tok_emb.weight = self.head.weight
        
        self.apply(self._init_weights)
        n_params = sum(p.numel() for p in self.parameters())
        print(f"MiniGPT 参数量: {n_params:,}")
    
    def _init_weights(self, module):
        if isinstance(module, nn.Linear):
            nn.init.normal_(module.weight, mean=0.0, std=0.02)
            if module.bias is not None:
                nn.init.zeros_(module.bias)
        elif isinstance(module, nn.Embedding):
            nn.init.normal_(module.weight, mean=0.0, std=0.02)
    
    def forward(self, idx, targets=None):
        B, T = idx.shape
        tok = self.tok_emb(idx)                                    # (B, T, C)
        pos = self.pos_emb(torch.arange(T, device=idx.device))    # (T, C)
        x = self.blocks(tok + pos)
        logits = self.head(self.ln_f(x))                           # (B, T, vocab)
        
        loss = None
        if targets is not None:
            loss = F.cross_entropy(logits.view(-1, logits.size(-1)), targets.view(-1))
        return logits, loss
    
    @torch.no_grad()
    def generate(self, idx, max_new_tokens, temperature=0.8, top_k=40):
        """自回归生成"""
        for _ in range(max_new_tokens):
            # 截断到 block_size
            idx_cond = idx[:, -self.config.block_size:]
            logits, _ = self(idx_cond)
            logits = logits[:, -1, :] / temperature
            
            # Top-k filtering
            if top_k is not None:
                v, _ = torch.topk(logits, min(top_k, logits.size(-1)))
                logits[logits < v[:, [-1]]] = float('-inf')
            
            probs = F.softmax(logits, dim=-1)
            idx_next = torch.multinomial(probs, num_samples=1)
            idx = torch.cat([idx, idx_next], dim=1)
        return idx

# ===== 在莎士比亚数据上训练 =====
def train_mini_gpt():
    """
    下载数据: 
    wget https://raw.githubusercontent.com/karpathy/char-rnn/master/data/tinyshakespeare/input.txt
    """
    import os
    
    # 读取数据（如果没有文件，用随机数据演示）
    data_path = "input.txt"
    if os.path.exists(data_path):
        with open(data_path, 'r') as f:
            text = f.read()
        print(f"数据长度: {len(text):,} 字符")
    else:
        print("⚠️ 未找到 input.txt，使用随机数据演示")
        text = "To be or not to be, that is the question. " * 1000
    
    # 字符级编码
    chars = sorted(set(text))
    stoi = {c: i for i, c in enumerate(chars)}
    itos = {i: c for c, i in stoi.items()}
    encode = lambda s: [stoi[c] for c in s]
    decode = lambda l: ''.join([itos[i] for i in l])
    
    data = torch.tensor(encode(text), dtype=torch.long)
    n = int(0.9 * len(data))
    train_data, val_data = data[:n], data[n:]
    
    # 配置
    config = GPTConfig()
    config.vocab_size = len(chars)
    
    device = 'cuda' if torch.cuda.is_available() else 'cpu'
    model = MiniGPT(config).to(device)
    optimizer = torch.optim.AdamW(model.parameters(), lr=3e-4)
    
    # 数据批次
    def get_batch(split, batch_size=32):
        data_split = train_data if split == 'train' else val_data
        ix = torch.randint(len(data_split) - config.block_size, (batch_size,))
        x = torch.stack([data_split[i:i+config.block_size] for i in ix]).to(device)
        y = torch.stack([data_split[i+1:i+config.block_size+1] for i in ix]).to(device)
        return x, y
    
    # 训练
    for step in range(1000):
        x, y = get_batch('train')
        _, loss = model(x, y)
        
        optimizer.zero_grad()
        loss.backward()
        nn.utils.clip_grad_norm_(model.parameters(), 1.0)  # 梯度裁剪
        optimizer.step()
        
        if step % 200 == 0:
            model.eval()
            val_x, val_y = get_batch('val')
            _, val_loss = model(val_x, val_y)
            model.train()
            print(f"Step {step:4d} | Train Loss: {loss.item():.4f} | Val Loss: {val_loss.item():.4f}")
    
    # 生成
    model.eval()
    context = torch.tensor([encode("To be ")], dtype=torch.long).to(device)
    generated = model.generate(context, max_new_tokens=200)
    print("\n===== 生成结果 =====")
    print(decode(generated[0].tolist()))

if __name__ == "__main__":
    train_mini_gpt()
```

---

## 实战 3：注意力权重可视化

```python
import torch
import matplotlib.pyplot as plt
import seaborn as sns
import numpy as np

def visualize_attention(sentence_tokens, attn_weights, layer=0, head=0):
    """
    可视化注意力权重热力图
    attn_weights: (layers, heads, seq_len, seq_len) 或 (heads, seq_len, seq_len)
    """
    if attn_weights.dim() == 4:
        weights = attn_weights[layer, head].detach().cpu().numpy()
    else:
        weights = attn_weights[head].detach().cpu().numpy()
    
    fig, ax = plt.subplots(figsize=(8, 8))
    sns.heatmap(weights, xticklabels=sentence_tokens, yticklabels=sentence_tokens,
                cmap='Blues', ax=ax, square=True, vmin=0, vmax=1)
    ax.set_title(f"Attention Weights (Layer {layer}, Head {head})")
    ax.set_xlabel("Key"); ax.set_ylabel("Query")
    plt.tight_layout(); plt.show()

# 使用 HuggingFace 模型获取真实注意力
def show_bert_attention():
    from transformers import BertTokenizer, BertModel
    
    tokenizer = BertTokenizer.from_pretrained('bert-base-uncased')
    model = BertModel.from_pretrained('bert-base-uncased', output_attentions=True)
    model.eval()
    
    text = "The cat sat on the mat"
    inputs = tokenizer(text, return_tensors='pt')
    tokens = tokenizer.convert_ids_to_tokens(inputs['input_ids'][0])
    
    with torch.no_grad():
        outputs = model(**inputs)
    
    # outputs.attentions: tuple of (batch, heads, seq, seq) per layer
    attn = outputs.attentions  # 12 层
    
    # 可视化第 0 层的 4 个头
    fig, axes = plt.subplots(1, 4, figsize=(24, 5))
    for head_idx, ax in enumerate(axes):
        weights = attn[0][0, head_idx].numpy()  # layer 0, batch 0
        sns.heatmap(weights, xticklabels=tokens, yticklabels=tokens,
                    cmap='Blues', ax=ax, square=True, vmin=0, vmax=0.5)
        ax.set_title(f"Head {head_idx}")
    plt.suptitle("BERT Layer 0 Attention Heads", fontsize=14)
    plt.tight_layout(); plt.show()

# show_bert_attention()  # 需要安装 transformers
```

---

## 实战 4：位置编码可视化

```python
import torch
import numpy as np
import matplotlib.pyplot as plt

def sinusoidal_pe(max_len, d_model):
    pe = torch.zeros(max_len, d_model)
    pos = torch.arange(0, max_len).unsqueeze(1).float()
    div = torch.exp(torch.arange(0, d_model, 2).float() * (-np.log(10000.0) / d_model))
    pe[:, 0::2] = torch.sin(pos * div)
    pe[:, 1::2] = torch.cos(pos * div)
    return pe

pe = sinusoidal_pe(100, 64)

fig, axes = plt.subplots(1, 2, figsize=(14, 5))

# 热力图
axes[0].imshow(pe.numpy(), aspect='auto', cmap='RdBu')
axes[0].set_xlabel("Dimension"); axes[0].set_ylabel("Position")
axes[0].set_title("Sinusoidal Positional Encoding")
axes[0].colorbar = plt.colorbar(axes[0].images[0], ax=axes[0])

# 不同维度的波形
for dim in [0, 1, 10, 11, 30, 31]:
    axes[1].plot(pe[:, dim].numpy(), label=f"dim {dim}", alpha=0.7)
axes[1].set_xlabel("Position"); axes[1].set_ylabel("Value")
axes[1].set_title("PE Waveforms at Different Dimensions")
axes[1].legend()

plt.tight_layout(); plt.show()

# 位置间的余弦相似度
from torch.nn.functional import cosine_similarity
sim = torch.zeros(50, 50)
for i in range(50):
    for j in range(50):
        sim[i, j] = cosine_similarity(pe[i].unsqueeze(0), pe[j].unsqueeze(0))

plt.figure(figsize=(6, 5))
plt.imshow(sim.numpy(), cmap='viridis')
plt.colorbar()
plt.title("Positional Encoding Cosine Similarity")
plt.xlabel("Position"); plt.ylabel("Position")
plt.show()
# 对角线为1，距离越远相似度越低，验证 PE 编码了位置距离信息
```

---

## 导航
⬅️ [[02-神经网络实战]] | ➡️ [[04-LLM工程实战]] | 🏠 [[../README|主页]]
