using Ryujinx.HLE.HOS.Ipc;
using Ryujinx.HLE.HOS.Kernel.Threading;
using Ryujinx.Horizon.Common;

namespace Ryujinx.HLE.HOS.Services.Npns
{
    [Service("npns:u")]
    class INpnsUser : IpcService
    {
        private KEvent _receiveEvent;
        private int _receiveHandle;

        public INpnsUser(ServiceCtx context) { }

        // Local sessions do not have a push transport. Keep the event unsignaled
        // rather than waking the game when there is no notification to read.
        [CommandCmif(5)]
        public ResultCode GetReceiveEvent(ServiceCtx context)
        {
            _receiveEvent ??= new KEvent(context.Device.System.KernelContext);
            if (_receiveHandle == 0 &&
                context.Process.HandleTable.GenerateHandle(_receiveEvent.ReadableEvent, out _receiveHandle) != Result.Success)
            {
                return ResultCode.NotAllocated;
            }

            context.Response.HandleDesc = IpcHandleDesc.MakeCopy(_receiveHandle);
            return ResultCode.Success;
        }

        [CommandCmif(8)]
        public ResultCode ListenToByName(ServiceCtx context) => ResultCode.Success;

        // Offline notification compatibility: the local ACNH endpoint accepts
        // an empty push address. Never substitute account credentials here.
        [CommandCmif(21)]
        public ResultCode CreateToken(ServiceCtx context)
        {
            (ulong position, ulong size) = context.Request.GetBufferType0x22();
            if (position != 0 && size != 0)
            {
                context.Memory.Write(position, (byte)0);
            }

            return ResultCode.Success;
        }

        [CommandCmif(23)]
        public ResultCode DestroyToken(ServiceCtx context) => ResultCode.Success;

        [CommandCmif(25)]
        public ResultCode QueryIsTokenValid(ServiceCtx context)
        {
            context.ResponseData.Write(false);
            return ResultCode.Success;
        }

        [CommandCmif(26)]
        public ResultCode ListenToMyApplicationId(ServiceCtx context) => ResultCode.Success;

        [CommandCmif(103)]
        public ResultCode GetState(ServiceCtx context)
        {
            context.ResponseData.Write(0u);
            return ResultCode.Success;
        }
    }
}
