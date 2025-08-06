import "../App.css"
import { CheckForUpdate } from '../../wailsjs/go/main/App';
import { useState } from 'react';

function ContainerControlProcces() {
    const withLoading = async (key: string, fn: () => Promise<void>) => {
        setLoading(key);
        try {
            await fn();
        } finally {
            setLoading(null);
        }
    };
    const handleCheckForUpdate = () =>
        withLoading("check_update", async () => {
            try {
                await CheckForUpdate();
                alert("Обновлений нет");
            } catch (err: any) {
                const msg = err?.toString?.() || String(err);
                alert("Ошибка: " + msg);
            }
        });

    const [loading, setLoading] = useState<string | null>(null);
    return (
        <div className="info-b">
            <div className="info-b-header">Управление процессом</div>
            <div className="vertical-button-group">
                <button className="action-btn" disabled={loading !== null} onClick={handleCheckForUpdate}>
                    {loading === "check_update" ? (<> <span className="spinner" /> Установка...</>) : "Проверить обновления"}
                </button>
            </div>
        </div>
    )
};

export default ContainerControlProcces;