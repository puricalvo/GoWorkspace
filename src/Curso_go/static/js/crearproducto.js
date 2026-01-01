var socket=new WebSocket("ws://localhost:8000/socket")
window.onload = function(){
    llenarMenu()
    var idcategoria = document.getElementById("cboCategoria").
    getAttribute("data-idcategoria")
    if (idcategoria != "0") {
        document.getElementById("cboCategoria").value=idcategoria 
    }

}

function mostrarAlerta() {

    obj = validarObligatorios()
    if (obj.error == true) {
        document.getElementById("divErrores").innerHTML = obj.contenido;
    }  
    if(obj.error == false) {
    confirmacion().then((result) => {
        if (result.value) {
            alerta()
            document.getElementById("frmEnviar").submit();
            socket.send("agregarproducto")
        }
      })
    }
}
