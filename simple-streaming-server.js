const NodeMediaServer = require('node-media-server');
const fs = require('fs');
const path = require('path');

// 确保存储目录存在
const storagePath = './storage';
const livePath = path.join(storagePath, 'live');

[storagePath, livePath].forEach(dir => {
    if (!fs.existsSync(dir)) {
        fs.mkdirSync(dir, { recursive: true });
    }
});

// 简化的流媒体服务器配置
const config = {
    rtmp: {
        port: 1935,
        chunk_size: 60000,
        gop_cache: true,
        ping: 30,
        ping_timeout: 60
    },
    http: {
        port: 8088,
        allow_origin: '*'
    },
    auth: {
        api: false,
        api_user: 'admin',
        api_pass: 'admin',
        play: false,
        publish: false
    }
};

// 创建流媒体服务器
const nms = new NodeMediaServer(config);

// 事件处理
nms.on('preConnect', (id, args) => {
    console.log('[NodeEvent on preConnect]', `id=${id} args=${JSON.stringify(args)}`);
});

nms.on('postConnect', (id, args) => {
    console.log('[NodeEvent on postConnect]', `id=${id} args=${JSON.stringify(args)}`);
});

nms.on('doneConnect', (id, args) => {
    console.log('[NodeEvent on doneConnect]', `id=${id} args=${JSON.stringify(args)}`);
});

nms.on('prePublish', (id, StreamPath, args) => {
    console.log('[NodeEvent on prePublish]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    // 验证流密钥（这里可以添加验证逻辑）
    const streamKey = StreamPath.split('/')[2];
    console.log(`🎥 开始推流: ${streamKey}`);
    
    // 创建流目录
    const streamDir = path.join(livePath, streamKey);
    if (!fs.existsSync(streamDir)) {
        fs.mkdirSync(streamDir, { recursive: true });
    }
});

nms.on('postPublish', (id, StreamPath, args) => {
    console.log('[NodeEvent on postPublish]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    const streamKey = StreamPath.split('/')[2];
    console.log(`✅ 推流成功: ${streamKey}`);
});

nms.on('donePublish', (id, StreamPath, args) => {
    console.log('[NodeEvent on donePublish]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    const streamKey = StreamPath.split('/')[2];
    console.log(`🛑 推流结束: ${streamKey}`);
});

nms.on('prePlay', (id, StreamPath, args) => {
    console.log('[NodeEvent on prePlay]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    const streamKey = StreamPath.split('/')[2];
    console.log(`👀 开始播放: ${streamKey}`);
});

nms.on('postPlay', (id, StreamPath, args) => {
    console.log('[NodeEvent on postPlay]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    const streamKey = StreamPath.split('/')[2];
    console.log(`✅ 播放成功: ${streamKey}`);
});

nms.on('donePlay', (id, StreamPath, args) => {
    console.log('[NodeEvent on donePlay]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    const streamKey = StreamPath.split('/')[2];
    console.log(`🛑 播放结束: ${streamKey}`);
});

// 启动服务器
nms.run();

console.log('🎥 简化流媒体服务器启动成功！');
console.log(`📡 RTMP推流地址: rtmp://localhost:${config.rtmp.port}/live/[stream_key]`);
console.log(`📺 RTMP播放地址: rtmp://localhost:${config.rtmp.port}/live/[stream_key]`);
console.log(`💾 存储路径: ${storagePath}`);
console.log('');
console.log('🔧 功能说明:');
console.log('   - 支持RTMP推流和播放');
console.log('   - 无需转码，直接转发');
console.log('   - 低延迟，适合实时直播');
console.log('   - 可与OBS Studio、FFmpeg等工具配合使用');
