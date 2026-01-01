var socket=new WebSocket("ws://localhost:8000/socket")
function mostrarAlerta(){
    // Validaciones
    var nombre = document.getElementById("txtnombre").value;
    var descripcion = document.getElementById("txtdescripcion").value;
    var exito=true;
    var contenido="<ul>";
        if(nombre == "" ){
        contenido+="<ol class='alert alert-danger mt-2'>Debe ingresar el nombre</ol>"
        exito=false
    }
        if(descripcion == "" ){
         contenido+="<ol class='alert alert-danger mt-2'>Debe ingresar la descripcion</ol>"
         exito=false
    } 
    contenido+="</ul>";
    document.getElementById("divErrores").innerHTML=contenido;
    
    if(exito){
    confirmacion().then((result) => {
        if (result.value) {
        alerta()
        socket.send("editarcategoria")
        document.getElementById("frmEnviar").submit();
        }
      })
    }
}
