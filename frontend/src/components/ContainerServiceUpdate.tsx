import { useState } from 'react';
import { 
    UpdateService, 
    SaveEnv, 
    GetEnvContent, 
    InstallService, 
    MigrateData, 
    SetupPowershell,
    SettingUpWsl, 
} from '../../wailsjs/go/main/App';
import '../App.css';
import { ContainerSystemInfoProps } from '../types';


function ContainerServiceUpdate({ info }: ContainerSystemInfoProps) {
    const [envContent, setEnvContent] = useState<string | null>(null);
    const [envEditing, setEnvEditing] = useState("");
    const [loading, setLoading] = useState<string | null>(null);

    const withLoading = async (key: string, fn: () => Promise<void>) => {
        setLoading(key);
        try {
            await fn();
        } finally {
            setLoading(null);
        }
    };

    const handleSettingUpWsl = () =>
        withLoading("wsl", async () => {
            try {
                await SettingUpWsl();
                alert("Зависимости успешно установлены");
            } catch (err: any) {
                const msg = err?.toString?.() || String(err);
                if (msg.startsWith("__OPEN_MODAL__:")) {
                    const content = msg.replace("__OPEN_MODAL__:", "");
                    setEnvContent(content);
                    setEnvEditing(content);
                } else {
                    alert("Ошибка: " + msg);
                }
            }
        });

    const handleSetupPowershellClick = () =>
        withLoading("powershell", async () => {
            try {
                await SetupPowershell(info);
                alert("Powershell успешно настроен");
            } catch (err: any) {
                const msg = err?.toString?.() || String(err);
                if (msg.startsWith("__OPEN_MODAL__:")) {
                    const content = msg.replace("__OPEN_MODAL__:", "");
                    setEnvContent(content);
                    setEnvEditing(content);
                } else {
                    alert("Ошибка: " + msg);
                }
            }
        });

    const handleMigrateClick = () =>
        withLoading("migrate", async () => {
            await MigrateData();
            alert("Миграция успешно прошла");
        });

    const handleInstallServiceClick = () =>
        withLoading("install", async () => {
            await InstallService();
            alert("Установлено успешно");
        });

    const handleUpdateClick = () =>
        withLoading("update", async () => {
            try {
                await UpdateService();
                alert("Обновление выполнено успешно.");
            } catch (err: any) {
                const msg = err?.toString?.() || String(err);
                if (msg.startsWith("__OPEN_MODAL__:")) {
                    const content = msg.replace("__OPEN_MODAL__:", "");
                    setEnvContent(content);
                    setEnvEditing(content);
                } else {
                    alert("Ошибка: " + msg);
                }
            }
        });

    const handleCheckEnv = () =>
        withLoading("checkenv", async () => {
            const res = await GetEnvContent();
            setEnvContent(res);
            setEnvEditing(res);
        });

    const handleEnvSave = async () => {
        setLoading("savenv");
        try {
            await SaveEnv(envEditing);
            alert(".env успешно сохранен.");
            setEnvContent(null);
        } catch (e) {
            alert("Ошибка при сохранении .env");
        } finally {
            setLoading(null);
        }
    };

    return (
        <div className="info-b">
            <div className="info-b-header">Установка/Обновление сервиса</div>
            <div className="vertical-button-group">
                <button className="action-btn" disabled={loading !== null || info.dockerExist} onClick={handleSettingUpWsl}>
                    {loading === "wsl" ? (<> <span className="spinner" /> Установка...</>) :  "Установить зависимости"}
                </button>
                <button className="action-btn" disabled={loading !== null || !info.dockerExist } onClick={handleUpdateClick}>
                    {loading === "update" ? (<> <span className="spinner" /> Обновление...</>) :  "Проверить и обновить сервис"}
                </button>
                <button className="action-btn" disabled={loading !== null || !info.dockerExist } onClick={handleCheckEnv}>
                    {loading === "checkenv" ? (<> <span className="spinner" /> Обновление...</>) :  "Проверить переменные окружения"}
                </button>
                <button className="action-btn" disabled={loading !== null || !info.dockerExist } onClick={handleInstallServiceClick}>
                    {loading === "install" ? (<> <span className="spinner" /> Обновление...</>) : "Установить/Обновить сервис"}
                </button>
                <button className="action-btn" disabled={loading !== null || !info.dockerExist } onClick={handleMigrateClick}>
                    {loading === "migrate" ?(<> <span className="spinner" /> Обновление...</>) : "Запустить миграцию"}
                </button>
                <button className="action-btn" disabled={loading !== null || !info.dockerExist } onClick={handleSetupPowershellClick}>
                    {loading === "powershell" ? (<> <span className="spinner" /> Обновление...</>)  : "Настроить Powershell"}
                </button>
            </div>

            {envContent !== null && (
                <div className="modal">
                    <div className="modal-content">
                        <h3>Редактирование .env</h3>
                        <textarea
                            value={envEditing}
                            onChange={(e) => setEnvEditing(e.target.value)}
                            style={{ width: '100%', height: '300px', fontFamily: 'monospace' }}
                        />
                        <button disabled={loading === "savenv"} onClick={handleEnvSave}>
                            {loading === "savenv" ? (<> <span className="spinner" /> Обновление...</>) :  "Сохранить"}
                        </button>
                        <button disabled={loading === "savenv"} onClick={() => setEnvContent(null)}>
                            Отмена
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}

export default ContainerServiceUpdate;