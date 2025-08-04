import { GetServiceLog } from '../../wailsjs/go/main/App';
import { useState } from 'react';

function ContainerLog() {
    const [log, setLog] = useState<string>("");
    const [loading, setLoading] = useState(false);

    const handleFetchLog = async () => {
        setLoading(true);
        try {
            const res = await GetServiceLog();
            setLog(res);
        } catch (e) {
            setLog("Ошибка при получении лога");
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="info-b">
            <div className="info-b-header">Лог сервиса</div>
            <button className="action-btn" onClick={handleFetchLog} disabled={loading} style={{width: "100%"}}>
                {loading ? "Загрузка..." : "Обновить"}
            </button>
            <pre className="log-output">{log || "Лог не загружен."}</pre>
        </div>
    );
}

export default ContainerLog;