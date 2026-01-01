
var socket=new WebSocket("ws://localhost:8000/socket")
function mostrarAlerta() {
    confirmacion().then((result) => {
        if (result.value) {
            alerta()
            //http
            document.getElementById("frmEnviar").submit();
            // web socket (tcp) es mas rapido
            socket.send("editarproducto")
        }
      })
} 



window.onload= function(){
    llenarMenu()
    document.getElementById("cboCategoria").value=document.getElementById("cboCategoria").
    getAttribute("data-idcategoria")

    
}