package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	appsv1alpha1 "github.com/tsilva/app-deployer-operator/api/v1alpha1"
)

type AppDeployerReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.example.com,resources=appdeployers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.example.com,resources=appdeployers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.example.com,resources=appdeployers/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the AppDeployer object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.3/pkg/reconcile
func (r *AppDeployerReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx).WithValues("appdeployer", req.NamespacedName)

	var appDeployer appsv1alpha1.AppDeployer
	if err := r.Get(ctx, req.NamespacedName, &appDeployer); err != nil {
		if apierrors.IsNotFound(err) {
			// Resource was deleted after the reconcile request; nothing to do.
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	desiredReplicas := appDeployer.Spec.Replicas
	if desiredReplicas == 0 {
		// Defensive fallback if defaulting is not applied by API server.
		desiredReplicas = 1
	}
	desiredPort := appDeployer.Spec.Port
	if desiredPort == 0 {
		// Defensive fallback if defaulting is not applied by API server.
		desiredPort = 80
	}

	labels := map[string]string{
		"app.kubernetes.io/name":       "app-deployer",
		"app.kubernetes.io/instance":   appDeployer.Name,
		"app.kubernetes.io/managed-by": "app-deployer-controller",
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      appDeployer.Name,
			Namespace: appDeployer.Namespace,
		},
	}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, deployment, func() error {
		if err := controllerutil.SetControllerReference(&appDeployer, deployment, r.Scheme); err != nil {
			return err
		}
		deployment.Labels = labels
		deployment.Spec.Replicas = ptr.To(desiredReplicas)
		deployment.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		deployment.Spec.Template.ObjectMeta.Labels = labels
		deployment.Spec.Template.Spec.Containers = []corev1.Container{
			{
				Name:  "app",
				Image: appDeployer.Spec.Image,
				Ports: []corev1.ContainerPort{
					{ContainerPort: desiredPort},
				},
			},
		}
		return nil
	}); err != nil {
		return ctrl.Result{}, err
	}

	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      appDeployer.Name,
			Namespace: appDeployer.Namespace,
		},
	}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
		if err := controllerutil.SetControllerReference(&appDeployer, service, r.Scheme); err != nil {
			return err
		}
		service.Labels = labels
		service.Spec.Type = corev1.ServiceTypeClusterIP
		service.Spec.Selector = labels
		service.Spec.Ports = []corev1.ServicePort{
			{
				Name:       "http",
				Port:       desiredPort,
				TargetPort: intstr.FromInt32(desiredPort),
				Protocol:   corev1.ProtocolTCP,
			},
		}
		return nil
	}); err != nil {
		return ctrl.Result{}, err
	}

	latestDeployment := &appsv1.Deployment{}
	if err := r.Get(ctx, types.NamespacedName{Name: appDeployer.Name, Namespace: appDeployer.Namespace}, latestDeployment); err != nil {
		return ctrl.Result{}, err
	}

	available := latestDeployment.Status.AvailableReplicas
	ready := available == desiredReplicas
	if appDeployer.Status.AvailableReplicas != available || appDeployer.Status.Ready != ready {
		appDeployer.Status.AvailableReplicas = available
		appDeployer.Status.Ready = ready
		if err := r.Status().Update(ctx, &appDeployer); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("updated AppDeployer status", "availableReplicas", available, "ready", ready)
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *AppDeployerReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.AppDeployer{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("appdeployer").
		Complete(r)
}
