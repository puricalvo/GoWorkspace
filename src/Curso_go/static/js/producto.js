var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function () {
    Paginar("tabla")
    llenarMenu()

    var idbuscado = document.getElementById("idcategoriabuscado").value;
    document.getElementById("idcategoriabusqueda").value=idbuscado;
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onmessage=function(e){
var data= e.data
    if(data=="editarproducto" || data=="agregarproducto"){
        setTimeout(()=>{
            document.getElementById("frmProductoForm").submit()
        },100)

    }else if(data.includes("eliminarproducto")){
        var array = data.split("*")
        var id = array[1]
        var frm=document.getElementById("frm")
            frm.action="/producto/eliminar/"+id
            frm.submit()
    }
}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

function mostrarAlerta(id){
    document.getElementById("txtid").value=id;
    confirmacion().then((result) => {
        if (result.value) {
            //Si, entra aca (La logica)
            socket.send("eliminarproducto*"+id)
            // eliminarproducto*1
            
        }
    })
}