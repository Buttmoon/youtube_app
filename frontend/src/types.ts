export type SystemInfo = {
    os: string;
    cpuUsage: number;
    memoryUsage: number;
    wslInstalled: boolean;
    wslIp: string;
    diskFreeGB: number;
    dockerExist: boolean;
    isBDUp: boolean;
    isBackUp: boolean;
};

export type ContainerSystemInfoProps = {
    info: SystemInfo
}